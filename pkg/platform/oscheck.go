package platform

import (
	"fmt"
	"os"
)

type WindowsVersionInfo struct {
	IsWindows    bool   `json:"isWindows"`
	IsSupported  bool   `json:"isSupported"`
	Major        uint32 `json:"major"`
	Minor        uint32 `json:"minor"`
	Build        uint32 `json:"build"`
	Kernel       string `json:"kernel"`
	OSName       string `json:"osName"`
	ErrorMessage string `json:"errorMessage"`
}

// ClassifyWindowsVersion maps an NT kernel major/minor/build tuple to a WindowsVersionInfo DTO.
func ClassifyWindowsVersion(major, minor, build uint32) WindowsVersionInfo {
	kernel := fmt.Sprintf("%d.%d.%d", major, minor, build)
	osName := "Windows"

	if major == 10 {
		if build >= 22000 {
			osName = "Windows 11"
		} else {
			osName = "Windows 10"
		}
	} else if major > 10 {
		osName = "Windows"
	} else if major == 6 && minor == 3 {
		osName = "Windows 8.1"
	} else if major == 6 && minor == 2 {
		osName = "Windows 8"
	} else if major == 6 && minor == 1 {
		osName = "Windows 7"
	} else if major == 6 && minor == 0 {
		osName = "Windows Vista"
	} else if major < 6 {
		osName = "Windows XP or older"
	}

	isSupported := major >= 10
	var errMsg string
	if !isSupported {
		errMsg = fmt.Sprintf(
			"YAWPS requires Windows 10 or Windows 11.\n\nDetected operating system: %s (NT kernel %s).\n\nWindows versions below 10 (such as Windows 7, 8, and 8.1) are not supported. Modern developer toolchains, NTFS directory junctions, and system APIs require Windows 10 or later. Please upgrade to Windows 10 or 11.",
			osName,
			kernel,
		)
	}

	return WindowsVersionInfo{
		IsWindows:    true,
		IsSupported:  isSupported,
		Major:        major,
		Minor:        minor,
		Build:        build,
		Kernel:       kernel,
		OSName:       osName,
		ErrorMessage: errMsg,
	}
}

// AssertWindows10OrAbove verifies the host runs Windows 10+ and aborts with exit code 1 if not.
func AssertWindows10OrAbove(isGui bool) bool {
	info := GetWindowsVersionInfo()
	if info.IsSupported {
		return true
	}

	if isGui {
		ShowNativeAlert("YAWPS - Unsupported Operating System", info.ErrorMessage)
	}

	fmt.Fprintln(os.Stderr, "\n======================================================================")
	fmt.Fprintln(os.Stderr, " [X] UNSUPPORTED OPERATING SYSTEM")
	fmt.Fprintln(os.Stderr, "======================================================================")
	fmt.Fprintln(os.Stderr, info.ErrorMessage)
	fmt.Fprintln(os.Stderr, "======================================================================")
	fmt.Fprintln(os.Stderr, "")

	os.Exit(1)
	return false
}
