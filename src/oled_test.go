package main

import (
	"math"
	"testing"
)

// testEDID builds an EDID: a base block with a name, and extension blocks.
func testEDID(name string, ext ...[]byte) []byte {
	b := make([]byte, 128)
	copy(b, []byte{0, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0})
	b[17], b[21], b[22], b[126] = 33, 80, 34, byte(len(ext))
	copy(b[72:], append([]byte{0, 0, 0, 0xFC, 0}, (name + "\n             ")[:13]...))
	for _, x := range ext {
		p := make([]byte, 128)
		copy(p, x)
		b = append(b, p...)
	}
	return b
}

func TestParseEDID(t *testing.T) {
	// CTA: a video block of 2, then HDR metadata: max 0x73 = 603 nits, min 0x02 = 0.0004 nits
	cta := []byte{2, 3, 4 + 3 + 7, 0, 2<<5 | 2, 16, 4, 7<<5 | 6, 6, 5, 1, 0x73, 0x60, 0x02}
	// DisplayID 2: display parameters (tag 0x21, 29 bytes), technology 2 = OLED
	did := append([]byte{0x70, 0x20, 32, 0, 0, 0x21, 0, 29}, make([]byte, 29)...)
	did[8+27] = 2<<4 | 2
	e := parseEDID(testEDID("AW3423DW", cta, did))
	if e.Name != "AW3423DW" || e.Year != 2023 || e.Tech != "oled" || math.Abs(e.MaxNits-603.7) > 1 || e.MinNits <= 0 || e.MinNits > 0.001 {
		t.Fatalf("%+v", e)
	}
	if e.inches() != 34.2 {
		t.Errorf("%v inches", e.inches())
	}
	did[8+27] = 1 << 4
	if e := parseEDID(testEDID("X", did)); e.Tech != "lcd" {
		t.Errorf("an LCD: %+v", e)
	}
	// broken ones: nothing read, no panic, at any cut and with any byte wrong
	full := testEDID("AW3423DW", cta, did)
	for i := range full {
		parseEDID(full[:i])
		x := append([]byte(nil), full...)
		x[i] = 0xFF
		parseEDID(x)
		x[i] = 0
		parseEDID(x)
	}
}

func TestOLEDGuess(t *testing.T) {
	for _, c := range []struct {
		name string
		e    edidInfo
		want string
	}{
		{"AW3423DWF", edidInfo{}, "yes"}, {"PG27AQDM", edidInfo{}, "yes"}, {"ROG PG32UCDM", edidInfo{}, "yes"}, {"XG27AQDMG", edidInfo{}, "yes"},
		{"LG ULTRAGEAR+", edidInfo{Tech: "oled"}, "yes"}, {"27GR95QE", edidInfo{}, "yes"}, {"MPG 321URX OLED", edidInfo{}, "yes"}, {"MPG271QRX", edidInfo{}, "yes"},
		{"Odyssey G80SD", edidInfo{}, "yes"}, {"FO32U2P", edidInfo{}, "yes"}, {"LG TV SSCR2", edidInfo{}, "yes"},
		{"Some HDR", edidInfo{MaxNits: 1000, MinNits: 0.0005}, "likely"}, {"Mini LED", edidInfo{MaxNits: 1000, MinNits: 0.02}, ""},
		{"VG27AQ", edidInfo{}, ""}, {"PG279QM", edidInfo{}, ""}, {"24G2W1G4", edidInfo{Tech: "lcd"}, "no"}, {"AW2521H", edidInfo{}, ""}, {"27GP850", edidInfo{}, ""}, {"MAG274QRF", edidInfo{}, ""}, {"", edidInfo{}, ""},
	} {
		if got := oledGuess(c.name, c.e); got != c.want {
			t.Errorf("%s %+v: %q, want %q", c.name, c.e, got, c.want)
		}
	}
}

func TestEDIDKey(t *testing.T) {
	if k := edidKey(`\\?\DISPLAY#DELA1E4#5&2ceb8d2b&0&UID4352#{e6f07b5f-ee97-4a90-b076-33f57bf4eaa7}`); k != `SYSTEM\CurrentControlSet\Enum\DISPLAY\DELA1E4\5&2ceb8d2b&0&UID4352\Device Parameters` {
		t.Error(k)
	}
	for _, bad := range []string{"", `\\?\USB#A#B#{x}`, `\\?\DISPLAY#..\..\X#B#{x}`, "DISPLAY#A"} {
		if k := edidKey(bad); k != "" {
			t.Errorf("%q: %q", bad, k)
		}
	}
}

func TestBrightness(t *testing.T) {
	for _, c := range [][3]uint32{{0, 100, 0}, {0, 255, 0}, {20, 80, 0}} {
		for p := 0; p <= 100; p++ {
			if got := brightPct(c[0], brightVal(c[0], c[1], p), c[1]); got < p-1 || got > p+1 {
				t.Errorf("%v: %d%% comes back as %d%%", c, p, got)
			}
		}
	}
	if brightPct(5, 5, 5) != 0 || brightPct(10, 3, 100) != 0 {
		t.Error("a broken range")
	}
}
