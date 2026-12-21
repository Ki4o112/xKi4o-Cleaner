package main

// The OLED page: what a screen says about itself (its EDID) and whether it
// is an OLED. Free of Windows calls, so the tests run on any OS. Which
// settings suit which use, and the panel test, are in the page.

import (
	"encoding/binary"
	"math"
	"regexp"
	"strings"
)

type edidInfo struct {
	Name    string  // "AW3423DW"
	Year    int     // when it was made
	WCM     int     // the picture's size in cm
	HCM     int     //
	Tech    string  // DisplayID 2: "oled", "lcd", "" = not said
	MaxNits float64 // the brightest and the darkest the screen says it can show in HDR; 0 = not said
	MinNits float64
}

// parseEDID reads the parts of an EDID the page needs. A broken or short one
// gives what could be read.
func parseEDID(b []byte) edidInfo {
	var e edidInfo
	if len(b) < 128 || binary.BigEndian.Uint64(b) != 0x00FFFFFFFFFFFF00 {
		return e
	}
	e.Year, e.WCM, e.HCM = int(b[17])+1990, int(b[21]), int(b[22])
	for o := 54; o+18 <= 126; o += 18 { // the four descriptors; FC = the name
		if b[o] == 0 && b[o+1] == 0 && b[o+3] == 0xFC {
			s, _, _ := strings.Cut(string(b[o+5:o+18]), "\n")
			e.Name = strings.TrimSpace(s)
		}
	}
	for o := 128; o+128 <= len(b); o += 128 {
		switch x := b[o : o+128]; x[0] {
		case 0x02:
			e.cta(x)
		case 0x70:
			e.displayID(x[1:127])
		}
	}
	return e
}

// cta: a CTA-861 block; its HDR static metadata has the light levels.
func (e *edidInfo) cta(x []byte) {
	end := min(int(x[2]), 127)
	for i := 4; i < end; {
		n := int(x[i] & 0x1F)
		if i+1+n > end {
			return
		}
		if d := x[i+1 : i+1+n]; x[i]>>5 == 7 && n >= 4 && d[0] == 6 && d[3] > 0 {
			e.MaxNits = 50 * math.Pow(2, float64(d[3])/32)
			if n >= 6 && d[5] > 0 {
				e.MinNits = e.MaxNits * math.Pow(float64(d[5])/255, 2) / 100
			}
		}
		i += 1 + n
	}
}

// displayID: a DisplayID 2 section; its display parameters say what the panel is.
func (e *edidInfo) displayID(x []byte) {
	if x[0]>>4 != 2 {
		return
	}
	end := min(4+int(x[1]), len(x))
	for i := 4; i+3 <= end; {
		n := int(x[i+2])
		if x[i] == 0 && n == 0 || i+3+n > end {
			return
		}
		if d := x[i+3 : i+3+n]; x[i] == 0x21 && n >= 28 {
			switch d[27] >> 4 & 7 {
			case 1:
				e.Tech = "lcd"
			case 2:
				e.Tech = "oled"
			}
		}
		i += 3 + n
	}
}

// reOLED: the names of OLED monitors that do not say it in another way.
var reOLED = regexp.MustCompile(`(?i)\bOLED|^AW(3423DWF?|34\d\dDWM|2725(DF|D|Q)|2726DM|3225(QF|DM))\b|\bPG(27AQD|27AQWP|27UCDM|32UCD|34WCD|39WCD|42UQ|48UQ|49WCD)|\bXG(27AQ(DM|WM)|27UCDM|32UCWM|34WCD)|\bFO(27|32|34|48)|` +
	`\b(27GR95QE|27GS9[35]QE|27GX(70|79)0|32GS95U|32GX8\d0|34GS95QE|34GX90|39GS95QE|39GX90|45GR95QE|45GS9[56]QE|45GX9\d0|48GQ900)|\b(MPG|MAG|MEG) ?(27[12]|3[24][12]|491)\w*(QPX?|URX|UPX|QRX|CQP)|\bG(60SD|80SD|81SF|85SB|85SD|93SC|93SD|95SC|95SD)\b|XENEON (27QHD|FLEX)|\bLG TV SSCR`)

// oledGuess: "yes" (the screen or its model says so), "likely" (it can go as
// dark as only an OLED does), "no" (it says it is an LCD) or "" (not said).
func oledGuess(name string, e edidInfo) string {
	switch {
	case e.Tech == "oled", reOLED.MatchString(name), reOLED.MatchString(e.Name):
		return "yes"
	case e.Tech == "lcd":
		return "no"
	case e.MinNits > 0 && e.MinNits <= 0.001:
		return "likely"
	}
	return ""
}

// inches: the picture's diagonal; 0 when the screen does not say its size.
func (e edidInfo) inches() float64 {
	return math.Round(math.Hypot(float64(e.WCM), float64(e.HCM))/2.54*10) / 10
}

// edidKey turns a monitor's device path (\\?\DISPLAY#DEL41D8#5&2ce…&UID4352#{…})
// into its registry key under Enum ("" when it is not one).
func edidKey(path string) string {
	p := strings.Split(strings.TrimPrefix(path, `\\?\`), "#")
	if len(p) < 3 || !strings.EqualFold(p[0], "DISPLAY") || strings.Contains(p[1]+p[2], `\`) {
		return ""
	}
	return `SYSTEM\CurrentControlSet\Enum\DISPLAY\` + p[1] + `\` + p[2] + `\Device Parameters`
}

// A screen's brightness goes from lo to hi in its own steps (0–100 mostly).
func brightPct(lo, now, hi uint32) int {
	if hi <= lo || now < lo {
		return 0
	}
	return int(math.Round(float64(now-lo) / float64(hi-lo) * 100))
}

func brightVal(lo, hi uint32, pct int) uint32 {
	return lo + uint32(math.Round(float64(hi-lo)*float64(pct)/100))
}
