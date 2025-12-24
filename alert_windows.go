package alert

import (
	"syscall"
	"unsafe"
)

var gMessageBoxW *syscall.LazyProc

func Show(title, content string) bool {
	if gMessageBoxW == nil {
		gMessageBoxW = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	}
	titlePtr, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return false
	}
	contentPtr, err := syscall.UTF16PtrFromString(content)
	if err != nil {
		return false
	}
	ret, _, _ := gMessageBoxW.Call(0, uintptr(unsafe.Pointer(contentPtr)), uintptr(unsafe.Pointer(titlePtr)), 0x00000004|0x00000020)
	return ret == 6
}
