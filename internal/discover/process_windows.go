//go:build windows

package discover

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// processQueryLimitedInformation is PROCESS_QUERY_LIMITED_INFORMATION (0x1000),
// sufficient for QueryFullProcessImageNameW on modern Windows.
const processQueryLimitedInformation = uint32(0x1000)

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procQueryFullProcessImage = kernel32.NewProc("QueryFullProcessImageNameW")
)

// fromProcess locates dbx.db through a running DBX.exe process. For a
// portable install the data file lives next to the executable's data\dbx.db.
func fromProcess() (string, error) {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return "", err
	}
	defer syscall.CloseHandle(snap)

	var pe syscall.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := syscall.Process32First(snap, &pe); err != nil {
		return "", err
	}
	for {
		name := syscall.UTF16ToString(pe.ExeFile[:])
		if strings.EqualFold(name, "DBX.exe") {
			if p, perr := processPath(pe.ProcessID); perr == nil {
				if db := portableDataFile(p); db != "" {
					return db, nil
				}
			}
		}
		if err := syscall.Process32Next(snap, &pe); err != nil {
			return "", err
		}
	}
}

// processPath returns the full path of the executable for the given PID.
func processPath(pid uint32) (string, error) {
	h, err := syscall.OpenProcess(processQueryLimitedInformation, false, pid)
	if err != nil {
		return "", err
	}
	defer syscall.CloseHandle(h)

	const maxPath = 32768
	buf := make([]uint16, maxPath)
	size := uint32(len(buf))
	r, _, e := procQueryFullProcessImage.Call(
		uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r == 0 {
		return "", e
	}
	return syscall.UTF16ToString(buf[:size]), nil
}

// portableDataFile returns <exeDir>\data\dbx.db when a portable.dbx marker
// sits next to the executable, otherwise "".
func portableDataFile(exePath string) string {
	dir := filepath.Dir(exePath)
	if fi, err := os.Stat(filepath.Join(dir, "portable.dbx")); err != nil || fi.IsDir() {
		return ""
	}
	cand := filepath.Join(dir, "data", "dbx.db")
	if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
		return cand
	}
	return ""
}
