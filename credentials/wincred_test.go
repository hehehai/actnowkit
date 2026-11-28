package credentials

import (
	"testing"
	"unsafe"
)

func TestWinCredentialLayout(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("64-bit CREDENTIALW layout assertions")
	}
	var c winCredential
	if got := unsafe.Sizeof(c); got != 80 {
		t.Fatalf("sizeof(winCredential) = %d, want 80", got)
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Flags", unsafe.Offsetof(c.Flags), 0},
		{"Type", unsafe.Offsetof(c.Type), 4},
		{"TargetName", unsafe.Offsetof(c.TargetName), 8},
		{"Comment", unsafe.Offsetof(c.Comment), 16},
		{"LastWritten", unsafe.Offsetof(c.LastWritten), 24},
		{"CredentialBlobSize", unsafe.Offsetof(c.CredentialBlobSize), 32},
		{"CredentialBlob", unsafe.Offsetof(c.CredentialBlob), 40},
		{"Persist", unsafe.Offsetof(c.Persist), 48},
		{"AttributeCount", unsafe.Offsetof(c.AttributeCount), 52},
		{"Attributes", unsafe.Offsetof(c.Attributes), 56},
		{"TargetAlias", unsafe.Offsetof(c.TargetAlias), 64},
		{"UserName", unsafe.Offsetof(c.UserName), 72},
	}
	for _, tc := range checks {
		if tc.got != tc.want {
			t.Errorf("offsetof(winCredential.%s) = %d, want %d", tc.name, tc.got, tc.want)
		}
	}
}

func TestWinCredTarget(t *testing.T) {
	cases := []struct {
		service, account string
		want             string
		wantErr          bool
	}{
		{Service, Account("deepseek"), "ActNow/vendor.deepseek", false},
		{"dev.hehehai.refto.licence", "licence", "dev.hehehai.refto.licence/licence", false},
		{"actnow.trial", "refto", "actnow.trial/refto", false},
		{"", "vendor.deepseek", "", true},
		{Service, "", "", true},
		{"ActNow\x00bad", "vendor.deepseek", "", true},
		{Service, "vendor.\x00bad", "", true},
	}
	for _, tc := range cases {
		got, err := winCredTarget(tc.service, tc.account)
		if (err != nil) != tc.wantErr {
			t.Errorf("winCredTarget(%q, %q) err=%v, wantErr=%v", tc.service, tc.account, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("winCredTarget(%q, %q) = %q, want %q", tc.service, tc.account, got, tc.want)
		}
	}
}
