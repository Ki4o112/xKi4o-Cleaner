//! The duplicate finder's heavy parts, called from Go through the DLL:
//! BLAKE3 for the whole-file hash, and the similar-photo fingerprint of a JPEG read at 1/8 size.
//! Build (the DLL is committed and embedded in the app):
//!   cargo build --release --target x86_64-pc-windows-gnu && cp target/x86_64-pc-windows-gnu/release/xkhash.dll ../xkhash.dll
//! blake3 picks SSE2/SSE4.1/AVX2/AVX-512 at run time, so old and new PCs get the same result, each at its best speed.

use blake3::Hasher;

#[no_mangle]
pub extern "C" fn xk_b3_new() -> *mut Hasher {
    Box::into_raw(Box::new(Hasher::new()))
}

/// # Safety
/// `h` comes from `xk_b3_new` and is not yet finished; `p` points to `n` readable bytes.
#[no_mangle]
pub unsafe extern "C" fn xk_b3_update(h: *mut Hasher, p: *const u8, n: usize) {
    if h.is_null() || (p.is_null() && n > 0) {
        return;
    }
    if n > 0 {
        (*h).update(std::slice::from_raw_parts(p, n));
    }
}

/// Writes the 32-byte hash to `out` and frees the hasher.
/// # Safety
/// `h` comes from `xk_b3_new` (used once here); `out` points to 32 writable bytes.
#[no_mangle]
pub unsafe extern "C" fn xk_b3_finish(h: *mut Hasher, out: *mut u8) {
    if h.is_null() {
        return;
    }
    let h = Box::from_raw(h);
    if !out.is_null() {
        std::ptr::copy_nonoverlapping(h.finalize().as_bytes().as_ptr(), out, 32);
    }
}

/// The similar-photo fingerprint (dHash, as `dHash` in similar.go) of a JPEG,
/// read at 1/8 of its size (the decoder skips most of the work for that).
/// Writes the hash and the picture's real width and height; 0 = done,
/// anything else = not read here (the Go reader then tries it).
/// # Safety
/// `p` points to `n` readable bytes; the out pointers to writable values.
#[no_mangle]
pub unsafe extern "C" fn xk_dhash_jpeg(p: *const u8, n: usize, out_hash: *mut u64, out_w: *mut u32, out_h: *mut u32) -> i32 {
    if p.is_null() || n == 0 || out_hash.is_null() || out_w.is_null() || out_h.is_null() {
        return 1;
    }
    let data = std::slice::from_raw_parts(p, n);
    // its own thread with a known stack: a broken file that makes the reader panic ends only that thread
    let r = std::thread::scope(|s| {
        std::thread::Builder::new().stack_size(8 << 20).spawn_scoped(s, || dhash_jpeg(data)).ok().and_then(|t| t.join().ok()).flatten()
    });
    match r {
        Some((h, w, hh)) => {
            *out_hash = h;
            *out_w = w;
            *out_h = hh;
            0
        }
        None => 2,
    }
}

fn dhash_jpeg(data: &[u8]) -> Option<(u64, u32, u32)> {
    let mut d = jpeg_decoder::Decoder::new(data);
    d.read_info().ok()?;
    let info = d.info()?;
    let (ow, oh) = (info.width as usize, info.height as usize);
    if ow == 0 || oh == 0 || ow * oh > 150_000_000 {
        return None; // the Go reader decides about a giant picture, as before
    }
    // 1/8 of the size, but not under ~144 px a side (small pictures keep their detail)
    let want = |v: usize| (v / 8).max(v.min(144)).max(1) as u16;
    let (w, h) = d.scale(want(ow), want(oh)).ok()?;
    let px = d.decode().ok()?;
    let (w, h) = (w as usize, h as usize);
    let step = match d.info()?.pixel_format {
        jpeg_decoder::PixelFormat::RGB24 => 3,
        jpeg_decoder::PixelFormat::L8 => 1,
        _ => return None, // CMYK and 16-bit: the Go reader
    };
    if w == 0 || h == 0 || px.len() < w * h * step {
        return None;
    }
    let gray = |x: usize, y: usize| -> f64 {
        let i = (y.min(h - 1) * w + x.min(w - 1)) * step;
        if step == 1 {
            px[i] as f64
        } else {
            0.299 * px[i] as f64 + 0.587 * px[i + 1] as f64 + 0.114 * px[i + 2] as f64
        }
    };
    // the mean of 3×3 points of each cell of a 9×8 grid, as cellGray in similar.go
    let (cw, ch) = (w as f64 / 9.0, h as f64 / 8.0);
    let cell = |cx: usize, cy: usize| -> f64 {
        let mut s = 0.0;
        for sy in 0..3 {
            for sx in 0..3 {
                s += gray(((cx as f64 + (sx as f64 + 0.5) / 3.0) * cw) as usize, ((cy as f64 + (sy as f64 + 0.5) / 3.0) * ch) as usize);
            }
        }
        s / 9.0
    };
    let mut hash = 0u64;
    for y in 0..8 {
        for x in 0..8 {
            hash <<= 1;
            if cell(x, y) > cell(x + 1, y) {
                hash |= 1;
            }
        }
    }
    Some((hash, ow as u32, oh as u32))
}

#[cfg(test)]
mod tests {
    #[test]
    fn known_vector() {
        // BLAKE3("abc") from the official test vectors
        let h = super::xk_b3_new();
        let mut out = [0u8; 32];
        unsafe {
            super::xk_b3_update(h, b"ab".as_ptr(), 2);
            super::xk_b3_update(h, b"c".as_ptr(), 1);
            super::xk_b3_finish(h, out.as_mut_ptr());
        }
        let hex: String = out.iter().map(|b| format!("{b:02x}")).collect();
        assert_eq!(hex, "6437b3ac38465133ffb63b75273a8db548c558465d79db03fd359c6cd5bd9d85");
    }

    #[test]
    fn broken_jpeg_is_refused_not_a_crash() {
        let (mut h, mut w, mut hh) = (0u64, 0u32, 0u32);
        for bad in [&b"not a picture"[..], &[0xff, 0xd8, 0xff, 0xc0, 0, 17, 8, 0xff, 0xff, 0xff, 0xff][..]] {
            let r = unsafe { super::xk_dhash_jpeg(bad.as_ptr(), bad.len(), &mut h, &mut w, &mut hh) };
            assert_ne!(r, 0);
        }
    }
}
