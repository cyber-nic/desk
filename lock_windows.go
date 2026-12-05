package main

import (
	"os"
	"syscall"
	"unsafe"
)

func lockFile(file *os.File) error {
	const exclusiveLock = 0x00000002
	lock := syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")
	var overlapped syscall.Overlapped
	ok, _, err := lock.Call(file.Fd(), exclusiveLock, 0, 1, 0, uintptr(unsafe.Pointer(&overlapped)))
	if ok == 0 {
		return err
	}
	return nil
}
