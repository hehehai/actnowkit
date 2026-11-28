//go:build windows

package credentials

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modAdvapi32     = windows.NewLazySystemDLL("advapi32.dll")
	procCredReadW   = modAdvapi32.NewProc("CredReadW")
	procCredWriteW  = modAdvapi32.NewProc("CredWriteW")
	procCredDeleteW = modAdvapi32.NewProc("CredDeleteW")
	procCredFree    = modAdvapi32.NewProc("CredFree")
)

func (k Keychain) useWinCred() bool {
	return k.Run == nil && k.File == "" && !guardOnce().off
}

func (k Keychain) get(account string) (string, error) {
	if !k.useWinCred() {
		return k.getViaSecurity(account)
	}
	return winCredGet(k.service(), account)
}

func (k Keychain) set(account, label, secret string) error {
	if !k.useWinCred() {
		return k.setViaSecurity(account, label, secret)
	}
	return winCredSet(k.service(), account, label, secret)
}

func (k Keychain) delete(account string) error {
	if !k.useWinCred() {
		return k.deleteViaSecurity(account)
	}
	return winCredDelete(k.service(), account)
}

func winCredGet(service, account string) (string, error) {
	target, err := winCredTarget(service, account)
	if err != nil {
		return "", err
	}
	targetPtr, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return "", err
	}
	var cred *winCredential
	r1, _, callErr := procCredReadW.Call(
		uintptr(unsafe.Pointer(targetPtr)),
		uintptr(credTypeGeneric),
		0,
		uintptr(unsafe.Pointer(&cred)),
	)
	runtime.KeepAlive(targetPtr)
	if r1 == 0 {
		if errors.Is(callErr, windows.ERROR_NOT_FOUND) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("wincred CredReadW: %w", callErr)
	}
	defer procCredFree.Call(uintptr(unsafe.Pointer(cred)))
	if cred == nil || cred.CredentialBlobSize == 0 || cred.CredentialBlob == nil {
		return "", nil
	}
	blob := unsafe.Slice(cred.CredentialBlob, cred.CredentialBlobSize)
	return string(blob), nil
}

func winCredSet(service, account, label, secret string) error {
	if secret == "" {
		return errors.New("credentials: empty secret")
	}
	blob := []byte(secret)
	if len(blob) > credMaxCredentialBlobSize {
		return fmt.Errorf("credentials: secret exceeds Windows Credential Manager limit (%d > %d bytes)", len(blob), credMaxCredentialBlobSize)
	}
	target, err := winCredTarget(service, account)
	if err != nil {
		return err
	}
	targetPtr, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	userPtr, err := windows.UTF16PtrFromString(account)
	if err != nil {
		return err
	}
	var commentPtr *uint16
	if label != "" {
		commentPtr, err = windows.UTF16PtrFromString(label)
		if err != nil {
			return err
		}
	}
	cred := winCredential{
		Type:               credTypeGeneric,
		TargetName:         targetPtr,
		Comment:            commentPtr,
		CredentialBlobSize: uint32(len(blob)),
		CredentialBlob:     &blob[0],
		Persist:            credPersistLocalMachine,
		UserName:           userPtr,
	}
	r1, _, callErr := procCredWriteW.Call(
		uintptr(unsafe.Pointer(&cred)),
		0,
	)
	runtime.KeepAlive(targetPtr)
	runtime.KeepAlive(userPtr)
	runtime.KeepAlive(commentPtr)
	runtime.KeepAlive(blob)
	if r1 == 0 {
		return fmt.Errorf("wincred CredWriteW: %w", callErr)
	}
	return nil
}

func winCredDelete(service, account string) error {
	target, err := winCredTarget(service, account)
	if err != nil {
		return err
	}
	targetPtr, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	r1, _, callErr := procCredDeleteW.Call(
		uintptr(unsafe.Pointer(targetPtr)),
		uintptr(credTypeGeneric),
		0,
	)
	runtime.KeepAlive(targetPtr)
	if r1 == 0 {
		if errors.Is(callErr, windows.ERROR_NOT_FOUND) {
			return nil
		}
		return fmt.Errorf("wincred CredDeleteW: %w", callErr)
	}
	return nil
}
