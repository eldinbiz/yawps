//go:build windows

package platform

import (
	"fmt"
	"syscall"
	"unsafe"
)

type osVersionInfoEx struct {
	dwOSVersionInfoSize uint32
	dwMajorVersion      uint32
	dwMinorVersion      uint32
	dwBuildNumber       uint32
	dwPlatformId        uint32
	szCSDVersion        [128]uint16
	wServicePackMajor   uint16
	wServicePackMinor   uint16
	wSuiteMask          uint16
	wProductType        byte
	wReserved           byte
}

var (
	modNtDll        = syscall.NewLazyDLL("ntdll.dll")
	procRtlGetVer   = modNtDll.NewProc("RtlGetVersion")
	modUser32       = syscall.NewLazyDLL("user32.dll")
	procMessageBoxW = modUser32.NewProc("MessageBoxW")
)

const (
	mbOK        = 0x00000000
	mbIconError = 0x00000010
)

func ShowNativeAlert(title, message string) {
	tPtr, _ := syscall.UTF16PtrFromString(title)
	mPtr, _ := syscall.UTF16PtrFromString(message)
	_, _, _ = procMessageBoxW.Call(
		0,
		uintptr(unsafe.Pointer(mPtr)),
		uintptr(unsafe.Pointer(tPtr)),
		uintptr(mbOK|mbIconError),
	)
}

func GetWindowsVersionInfo() WindowsVersionInfo {
	var info osVersionInfoEx
	info.dwOSVersionInfoSize = uint32(unsafe.Sizeof(info))

	ret, _, _ := procRtlGetVer.Call(uintptr(unsafe.Pointer(&info)))
	if ret != 0 {
		return WindowsVersionInfo{
			IsWindows:    true,
			IsSupported:  false,
			Kernel:       "unknown",
			OSName:       "Unknown Windows",
			ErrorMessage: fmt.Sprintf("Failed to query Windows version via RtlGetVersion (NTSTATUS 0x%X). YAWPS requires Windows 10 or Windows 11.", uint32(ret)),
		}
	}

	return ClassifyWindowsVersion(info.dwMajorVersion, info.dwMinorVersion, info.dwBuildNumber)
}
