//go:build windows

package services

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func enumerateRunningProcesses() []string {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snap, &entry); err != nil {
		return nil
	}

	var out []string
	for {
		name := windows.UTF16ToString(entry.ExeFile[:])
		if name != "" {
			out = append(out, name)
		}
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	return out
}
