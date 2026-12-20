//go:build windows

package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// ---------------------------------------------------------------- Windows Update

func deliveryOptimizationSize() int64 {
	d := j(P.windir, `ServiceProfiles\NetworkService\AppData\Local\Microsoft\Windows\DeliveryOptimization\Cache`)
	fi, err := os.Lstat(d)
	if err != nil || !fi.IsDir() {
		return 0
	}
	s, _ := sizeOf(planned{d, fi})
	return s
}

// stopService stops a running service and reports whether it was running.
func stopService(m *mgr.Mgr, name string) bool {
	s, err := m.OpenService(name)
	if err != nil {
		return false
	}
	defer s.Close()
	st, err := s.Query()
	if err != nil || st.State == svc.Stopped {
		return false
	}
	if _, err = s.Control(svc.Stop); err != nil {
		return true
	}
	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		if st, err = s.Query(); err != nil || st.State == svc.Stopped {
			break
		}
		time.Sleep(300 * time.Millisecond)
	}
	return true
}

func startService(m *mgr.Mgr, name string) {
	s, err := m.OpenService(name)
	if err != nil {
		return
	}
	defer s.Close()
	_ = s.Start()
}

func cleanWindowsUpdate(c *cleanCtx) (int64, string, error) {
	app.critical.Store(true)
	defer app.critical.Store(false)

	// The download cache is locked while the update service runs, so it is
	// stopped for a moment and started again afterwards - only if it was
	// running before.
	var restart []string
	m, err := mgr.Connect()
	if err == nil {
		for _, name := range []string{"wuauserv", "bits"} {
			if stopService(m, name) {
				restart = append(restart, name)
			}
		}
	}
	st := cleanWith(findItem("wucache").targets(), c.cl)
	c.files = st
	if m != nil {
		for i := len(restart) - 1; i >= 0; i-- {
			startService(m, restart[i])
		}
		m.Disconnect()
	}
	do, _, _ := measureFree(func() error {
		_, _, e := runPS(3*time.Minute, "Delete-DeliveryOptimizationCache -Force -ErrorAction SilentlyContinue")
		return e
	})
	return st.bytes + do, "", nil
}

func cleanComponentStore(c *cleanCtx) (int64, string, error) {
	app.critical.Store(true)
	defer app.critical.Store(false)
	args := []string{"/Online", "/Cleanup-Image", "/StartComponentCleanup"}
	if c.opts.ResetBase {
		args = append(args, "/ResetBase")
	}
	last := -1
	var code int
	freed, _, err := measureFree(func() error {
		var e error
		code, e = runStream(sys32("dism.exe"), args, func(line string, _ bool) {
			if p := percentIn(line); p >= 0 && int(p) != last {
				last = int(p)
				c.note(fmt.Sprintf("%d%%", last))
			}
		})
		return e
	})
	if code != 0 && code != 3010 {
		if err == nil {
			err = errors.New(T("err.dism", code))
		}
		return freed, "", err
	}
	return freed, "", nil
}

// ---------------------------------------------------------------- restore point

var (
	srclient               = windows.NewLazySystemDLL("srclient.dll")
	procSRSetRestorePointW = srclient.NewProc("SRSetRestorePointW")
)

// RESTOREPOINTINFOW (packed, but naturally aligned): 4 + 4 + 8 + 512 bytes.
type restorePointInfo struct {
	eventType uint32
	rpType    uint32
	seq       int64
	desc      [256]uint16
}

// srRestorePoint asks System Restore directly (much faster than starting
// PowerShell). It reports the Win32 status of the call.
func srRestorePoint() (ok bool, status uint32) {
	if procSRSetRestorePointW.Find() != nil {
		return false, 1
	}
	withCOM(func() {
		info := restorePointInfo{eventType: 100, rpType: 12} // BEGIN_SYSTEM_CHANGE, MODIFY_SETTINGS
		copy(info.desc[:255], windows.StringToUTF16(rpOwnDesc))
		var st [12]byte // STATEMGRSTATUS (packed): nStatus, llSequenceNumber
		r, _, _ := procSRSetRestorePointW.Call(uintptr(unsafe.Pointer(&info)), uintptr(unsafe.Pointer(&st[0])))
		status = binary.LittleEndian.Uint32(st[:4])
		if r == 0 || status != 0 {
			return
		}
		end := restorePointInfo{eventType: 101, rpType: 12, seq: int64(binary.LittleEndian.Uint64(st[4:]))} // END_SYSTEM_CHANGE
		r, _, _ = procSRSetRestorePointW.Call(uintptr(unsafe.Pointer(&end)), uintptr(unsafe.Pointer(&st[0])))
		status = binary.LittleEndian.Uint32(st[:4])
		ok = r != 0 && status == 0
	})
	return ok, status
}

// rpMu keeps restore points one at a time (a cleaning and a tweak may ask
// at the same moment; System Restore and the frequency setting below are
// shared).
var rpMu sync.Mutex

func createRestorePoint() bool {
	rpMu.Lock()
	defer rpMu.Unlock()
	const key = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\SystemRestore`
	const val = "SystemRestorePointCreationFrequency"
	// Windows allows one restore point per 24 hours by default. The limit
	// is lifted only for this call, and only if the user has no own setting.
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, key, registry.QUERY_VALUE|registry.SET_VALUE)
	own := true
	if err == nil {
		if _, _, e := k.GetIntegerValue(val); e != nil {
			own = false
			_ = k.SetDWordValue(val, 0)
		}
	}
	defer func() {
		if err == nil {
			if !own {
				_ = k.DeleteValue(val)
			}
			k.Close()
		}
	}()
	if ok, _ := srRestorePoint(); ok {
		trimOwnRestorePoints()
		return true
	}
	// System Restore may be off for the drive: PowerShell turns it on and
	// makes the point.
	script := fmt.Sprintf("try { Enable-ComputerRestore -Drive '%s\\' -ErrorAction Stop; "+
		"Checkpoint-Computer -Description '"+rpOwnDesc+"' -RestorePointType 'MODIFY_SETTINGS' -ErrorAction Stop; exit 0 } catch { exit 1 }", systemDrive())
	_, code, _ := runPS(4*time.Minute, script)
	if code == 0 {
		trimOwnRestorePoints()
	}
	return code == 0
}

// restorePointTicking makes a restore point and calls tick every second
// meanwhile (so the page can show that it is still working).
func restorePointTicking(tick func(sec int)) bool {
	done := make(chan bool, 1)
	go func() {
		defer func() {
			if recover() != nil {
				done <- false
			}
		}()
		done <- createRestorePoint()
	}()
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for sec := 1; ; sec++ {
		select {
		case ok := <-done:
			return ok
		case <-t.C:
			tick(sec)
		}
	}
}

// ---------------------------------------------------------------- drives

type driveRow struct {
	Letter string `json:"letter"`
	Label  string `json:"label"`
	Total  int64  `json:"total"`
	Free   int64  `json:"free"`
	Media  string `json:"media"`
	Disk   string `json:"disk"` // the physical disk's number ("" when unknown)
	System bool   `json:"system,omitempty"`
}

// getDrives: the fixed drives with label, size, free space, the physical
// disk's number and its kind, read straight from Windows (it was a
// PowerShell, one of the several the start page started together).
func getDrives() []driveRow {
	var rows []driveRow
	mask, _ := windows.GetLogicalDrives()
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		rp, _ := windows.UTF16PtrFromString(root)
		if windows.GetDriveType(rp) != windows.DRIVE_FIXED {
			continue
		}
		t, f := diskSpace(root)
		r := driveRow{Letter: root[:1], Total: int64(t), Free: int64(f), Media: "Unknown", System: strings.EqualFold(root[:2], systemDrive())}
		var label [windows.MAX_PATH + 1]uint16
		if windows.GetVolumeInformation(rp, &label[0], uint32(len(label)), nil, nil, nil, nil, 0) == nil {
			r.Label = windows.UTF16ToString(label[:])
		}
		if n, ok := volumeDiskNumber(root[:2]); ok {
			r.Disk = strconv.Itoa(int(n))
			r.Media = diskMediaKind(n)
		}
		rows = append(rows, r)
	}
	return rows
}

// volumeDiskNumber: the physical disk a volume ("C:") is on.
func volumeDiskNumber(vol string) (uint32, bool) {
	h, err := openDevice(`\\.\` + vol)
	if err != nil {
		return 0, false
	}
	defer windows.CloseHandle(h)
	var dn struct{ deviceType, number, partition uint32 } // STORAGE_DEVICE_NUMBER
	var got uint32
	const ioctlStorageGetDeviceNumber = 0x2D1080
	if windows.DeviceIoControl(h, ioctlStorageGetDeviceNumber, nil, 0, (*byte)(unsafe.Pointer(&dn)), uint32(unsafe.Sizeof(dn)), &got, nil) != nil {
		return 0, false
	}
	return dn.number, true
}

// diskMediaKind: "HDD" when the disk has a seek penalty (a spinning disk),
// "SSD" when not or when it takes TRIM: what Windows' own Optimize Drives
// goes by. "Unspecified" when the disk answers neither.
func diskMediaKind(n uint32) string {
	h, err := openDevice(`\\.\PhysicalDrive` + strconv.Itoa(int(n)))
	if err != nil {
		return "Unspecified"
	}
	defer windows.CloseHandle(h)
	if seek, ok := storageFlag(h, 7); ok { // StorageDeviceSeekPenaltyProperty
		if seek {
			return "HDD"
		}
		return "SSD"
	}
	if trim, ok := storageFlag(h, 8); ok && trim { // StorageDeviceTrimProperty
		return "SSD"
	}
	return "Unspecified"
}

// storageFlag asks a disk one yes/no property (IOCTL_STORAGE_QUERY_PROPERTY:
// DEVICE_SEEK_PENALTY_DESCRIPTOR and DEVICE_TRIM_DESCRIPTOR have the same shape).
func storageFlag(h windows.Handle, property uint32) (on, ok bool) {
	q := struct {
		propertyID, queryType uint32  // PropertyStandardQuery
		_                     [4]byte // AdditionalParameters: drivers refuse a shorter query
	}{propertyID: property}
	var d struct {
		version, size uint32
		flag          byte
		_             [3]byte
	}
	var got uint32
	const ioctlStorageQueryProperty = 0x2D1400
	if windows.DeviceIoControl(h, ioctlStorageQueryProperty, (*byte)(unsafe.Pointer(&q)), uint32(unsafe.Sizeof(q)), (*byte)(unsafe.Pointer(&d)), uint32(unsafe.Sizeof(d)), &got, nil) != nil || got < 9 {
		return false, false
	}
	return d.flag != 0, true
}

// openDevice opens a volume or disk only to ask it questions (no access
// rights needed, so it works without admin).
func openDevice(path string) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(p, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
}

// ---------------------------------------------------------------- repair

type repairStep struct {
	head string
	exe  string
	args []string
	from float64 // progress range on the bar
	to   float64
}

func repairPlan(kind string) []repairStep {
	dismStep := repairStep{T("repair.dism"), sys32("dism.exe"),
		[]string{"/Online", "/Cleanup-Image", "/RestoreHealth"}, 0, 50}
	sfcStep := repairStep{T("repair.sfc"), sys32("sfc.exe"), []string{"/scannow"}, 50, 100}
	switch kind {
	case "full":
		return []repairStep{dismStep, sfcStep}
	case "sfc":
		sfcStep.from = 0
		return []repairStep{sfcStep}
	case "chkdsk":
		return []repairStep{{T("repair.chkdsk", systemDrive()), sys32("chkdsk.exe"),
			[]string{systemDrive(), "/scan"}, 0, 100}}
	}
	// one drive: "scan:E" (read-only check), "fix:E" (find and fix bad sectors)
	if what, l, ok := strings.Cut(kind, ":"); ok && validLetter(l) && driveFixed(strings.ToUpper(l)+`:\`) {
		drive := strings.ToUpper(l) + ":"
		switch what {
		case "scan":
			return []repairStep{{T("repair.chkdsk", drive), sys32("chkdsk.exe"), []string{drive, "/scan"}, 0, 100}}
		case "fix":
			if strings.EqualFold(drive, systemDrive()) {
				return nil // the system drive can only be checked like this at a restart
			}
			// /r reads every sector and moves what it can off the bad ones;
			// /x takes the drive away from programs for the time of the check
			return []repairStep{{T("repair.chkfix", drive), sys32("chkdsk.exe"), []string{drive, "/r", "/x"}, 0, 100}}
		}
	}
	return nil
}

func runRepair(kind string) (bool, string) {
	steps := repairPlan(kind)
	if len(steps) == 0 {
		return false, T("repair.unknown")
	}
	app.critical.Store(true)
	defer app.critical.Store(false)
	var summary []string
	ok := true
	for _, s := range steps {
		emit("repair-head", map[string]string{"text": s.head})
		lastPct := -1.0
		code, err := runStream(s.exe, s.args, func(line string, replace bool) {
			emit("repair-line", map[string]any{"text": line, "replace": replace})
			if p := percentIn(line); p >= 0 {
				v := s.from + (s.to-s.from)*p/100
				if math.Abs(v-lastPct) >= 0.5 {
					lastPct = v
					emit("repair-progress", map[string]float64{"pct": v})
				}
			}
		})
		name := strings.ToUpper(strings.TrimSuffix(strings.ToLower(filepathBase(s.exe)), ".exe"))
		switch {
		case err != nil && code < 0:
			ok = false
			summary = append(summary, T("repair.nostart", name))
		case name == "CHKDSK" && code == 1:
			summary = append(summary, T("repair.chkfixed"))
		case name == "CHKDSK" && code != 0 && code != 2:
			ok = false
			summary = append(summary, T("repair.chkbad"))
		case name == "CHKDSK":
			summary = append(summary, T("repair.chkok"))
		case name == "DISM" && code != 0 && code != 3010:
			ok = false
			summary = append(summary, T("repair.dismbad", code))
		case name == "DISM":
			summary = append(summary, T("repair.dismok"))
		case name == "SFC":
			summary = append(summary, T("repair.sfcok"))
		}
	}
	return ok, strings.Join(summary, " ")
}

func filepathBase(p string) string {
	if i := strings.LastIndexAny(p, `\/`); i >= 0 {
		return p[i+1:]
	}
	return p
}
