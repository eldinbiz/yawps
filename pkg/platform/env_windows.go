//go:build windows

package platform

import (
	"errors"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

type WindowsEnvStore struct{}

func NewDefaultEnvStore() EnvStore {
	return &WindowsEnvStore{}
}

func (w *WindowsEnvStore) ReadUserPath() (string, bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return "", false, nil
		}
		return "", false, err
	}
	defer k.Close()

	val, valType, err := k.GetStringValue("Path")
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return "", false, nil
		}
		return "", false, err
	}
	return val, valType == registry.EXPAND_SZ, nil
}

func (w *WindowsEnvStore) WriteUserPath(value string, asExpandSZ bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Environment`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	if asExpandSZ {
		return k.SetExpandStringValue("Path", value)
	}
	return k.SetStringValue("Path", value)
}

func (w *WindowsEnvStore) ReadUserEnvVar(name string) (string, bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return "", false, nil
		}
		return "", false, err
	}
	defer k.Close()

	val, _, err := k.GetStringValue(name)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return "", false, nil
		}
		return "", false, err
	}
	return val, true, nil
}

func (w *WindowsEnvStore) WriteUserEnvVar(name, value string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Environment`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(name, value)
}

func (w *WindowsEnvStore) DeleteUserEnvVar(name string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	defer k.Close()

	err = k.DeleteValue(name)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}

func (w *WindowsEnvStore) ReadSystemEnvVar(name string) (string, bool, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return "", false, nil
		}
		return "", false, err
	}
	defer k.Close()

	val, _, err := k.GetStringValue(name)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return "", false, nil
		}
		return "", false, err
	}
	return val, true, nil
}

func expandRegistryPath(raw string) string {
	if raw == "" {
		return ""
	}
	expanded, err := registry.ExpandString(raw)
	if err != nil {
		return raw
	}
	return expanded
}

func (w *WindowsEnvStore) GetEffectivePathDirs() []string {
	var dirs []string
	seen := make(map[string]struct{})
	appendRaw := func(raw string) {
		for _, p := range cleanPathList(raw) {
			key := strings.ToLower(p)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			dirs = append(dirs, p)
		}
	}

	readAny := false
	if sysKey, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`, registry.QUERY_VALUE); err == nil {
		if sysPath, _, err := sysKey.GetStringValue("Path"); err == nil {
			appendRaw(expandRegistryPath(sysPath))
			readAny = true
		}
		sysKey.Close()
	}

	if usrRaw, _, err := w.ReadUserPath(); err == nil {
		appendRaw(expandRegistryPath(usrRaw))
		readAny = true
	}

	if !readAny {
		appendRaw(os.Getenv("PATH"))
	}

	return dirs
}

func (w *WindowsEnvStore) BroadcastSettingChange() {
	sendMsg := modUser32.NewProc("SendMessageTimeoutW")
	envStr, _ := syscall.UTF16PtrFromString("Environment")
	_, _, _ = sendMsg.Call(
		0xffff, // HWND_BROADCAST
		0x001a, // WM_SETTINGCHANGE
		0,
		uintptr(unsafe.Pointer(envStr)),
		0x0002, // SMTO_ABORTIFHUNG
		5000,
		0,
	)
}
