//! BLAKE3 for the duplicate finder's whole-file hash, called from Go through the DLL.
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
}
