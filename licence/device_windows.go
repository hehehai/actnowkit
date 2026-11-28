//go:build windows

package licence

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows"
	winreg "golang.org/x/sys/windows/registry"
)

func platformUUID() (string, error) {
	k, err := winreg.OpenKey(
		winreg.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Cryptography`,
		winreg.QUERY_VALUE|winreg.WOW64_64KEY,
	)
	if err != nil {
		return "", fmt.Errorf("open MachineGuid key: %w", err)
	}
	defer k.Close()
	raw, _, err := k.GetStringValue("MachineGuid")
	if err != nil {
		return "", fmt.Errorf("read MachineGuid: %w", err)
	}
	return normalizeMachineGUID(raw)
}

func thisDevice() DeviceInfo {
	name := winComputerName()
	if name == "" {
		name, _ = os.Hostname()
	}
	return DeviceInfo{
		Name:  name,
		Model: winSystemModel(),
		OS:    winOSVersion(),
	}
}

func winComputerName() string {
	for _, format := range []uint32{windows.ComputerNameDnsHostname, windows.ComputerNameNetBIOS} {
		var n uint32
		_ = windows.GetComputerNameEx(format, nil, &n)
		if n == 0 {
			continue
		}
		buf := make([]uint16, n)
		if err := windows.GetComputerNameEx(format, &buf[0], &n); err == nil && n > 0 {
			if s := strings.TrimSpace(windows.UTF16ToString(buf[:n])); s != "" {
				return s
			}
		}
	}
	return ""
}

func winOSVersion() string {
	v := windows.RtlGetVersion()
	if v == nil || v.MajorVersion == 0 {
		return ""
	}
	return fmt.Sprintf("Windows %d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
}

func winSystemModel() string {
	k, err := winreg.OpenKey(
		winreg.LOCAL_MACHINE,
		`HARDWARE\DESCRIPTION\System\BIOS`,
		winreg.QUERY_VALUE|winreg.WOW64_64KEY,
	)
	if err != nil {
		return ""
	}
	defer k.Close()
	s, _, err := k.GetStringValue("SystemProductName")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(s)
}

func checkSelf(string) error { return ErrSelfCheckUnsupported }

func checkBundle(string, string) error { return ErrSelfCheckUnsupported }
