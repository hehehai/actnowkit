package credentials

import (
	"errors"
	"strings"
)

// Win32 Credential Manager constants (wincred.h).
const (
	credTypeGeneric           = 1       // CRED_TYPE_GENERIC
	credPersistLocalMachine   = 2       // CRED_PERSIST_LOCAL_MACHINE
	credMaxCredentialBlobSize = 5 * 512 // CRED_MAX_CREDENTIAL_BLOB_SIZE (2560 bytes)
)

// winFiletime matches Win32 FILETIME.
type winFiletime struct {
	LowDateTime  uint32
	HighDateTime uint32
}

// winCredential matches Win32 CREDENTIALW (wincred.h).
// Kept platform-independent so unit tests can assert its memory layout on
// Linux and macOS as well as Windows.
type winCredential struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        winFiletime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

// winCredTarget builds the Windows Credential Manager TargetName from a
// service and account, isolating items across services and accounts.
func winCredTarget(service, account string) (string, error) {
	if service == "" || account == "" {
		return "", errors.New("credentials: empty service or account")
	}
	if strings.ContainsRune(service, '\x00') || strings.ContainsRune(account, '\x00') {
		return "", errors.New("credentials: service or account contains NUL")
	}
	return service + "/" + account, nil
}
