package main

import (
	"encoding/json"
	"testing"
	"time"
)

// The drives read straight from Windows agree with what PowerShell said before.
func TestDrivesNative(t *testing.T) {
	const old = `$r=@(); foreach ($v in (Get-Volume | Where-Object { $_.DriveLetter -and $_.DriveType -eq 'Fixed' } | Sort-Object DriveLetter)) { ` +
		`$m='Unknown'; $dn=''; try { $p=Get-Partition -DriveLetter $v.DriveLetter -ErrorAction Stop; $dn=[string]$p.DiskNumber; ` +
		`$pd=Get-PhysicalDisk -ErrorAction SilentlyContinue | Where-Object { $_.DeviceId -eq [string]$p.DiskNumber } | Select-Object -First 1; ` +
		`if ($pd) { $m=[string]$pd.MediaType } } catch {}; ` +
		`$r += [pscustomobject]@{ letter=[string]$v.DriveLetter; label=[string]$v.FileSystemLabel; total=[int64]$v.Size; free=[int64]$v.SizeRemaining; media=$m; disk=$dn } }; ` +
		`ConvertTo-Json -InputObject @($r) -Compress`
	t0 := time.Now()
	got := getDrives()
	native := time.Since(t0)
	t0 = time.Now()
	out, _, err := runPS(90*time.Second, old)
	ps := time.Since(t0)
	var want []driveRow
	if err != nil || json.Unmarshal([]byte(out), &want) != nil {
		t.Fatalf("PowerShell: %v %q", err, out)
	}
	t.Logf("native %v: %+v", native.Round(time.Microsecond), got)
	t.Logf("PowerShell %v: %+v", ps.Round(time.Millisecond), want)
	if len(got) == 0 || len(got) != len(want) {
		t.Fatalf("%d drives, PowerShell %d", len(got), len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.Letter != w.Letter || g.Label != w.Label || g.Total != w.Total || g.Disk != w.Disk {
			t.Errorf("drive %s: %+v, PowerShell %+v", w.Letter, g, w)
		}
		if (w.Media == "SSD" || w.Media == "HDD") && g.Media != w.Media {
			t.Errorf("drive %s: %s, PowerShell %s", w.Letter, g.Media, w.Media)
		}
	}
}
