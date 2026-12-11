package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func openBrowser(url string) error {
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(url))), 0, 0, 1)
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW %d", r)
	}
	return nil
}
func notify(s string) {
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("FW Socket Monitor"))), 0)
}
