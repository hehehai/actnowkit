package licence

import "testing"

func TestNormalizeMachineGUID(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"a1b2c3d4-e5f6-7890-abcd-ef1234567890", "A1B2C3D4-E5F6-7890-ABCD-EF1234567890", false},
		{"  {a1b2c3d4-e5f6-7890-abcd-ef1234567890}\r\n", "A1B2C3D4-E5F6-7890-ABCD-EF1234567890", false},
		{"{ A1B2C3D4-E5F6-7890-ABCD-EF1234567890 }", "A1B2C3D4-E5F6-7890-ABCD-EF1234567890", false},
		{"", "", true},
		{"   ", "", true},
		{"{}", "", true},
		{"{   }", "", true},
	}
	for _, tc := range cases {
		got, err := normalizeMachineGUID(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("normalizeMachineGUID(%q) err=%v, wantErr=%v", tc.in, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("normalizeMachineGUID(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDeviceIDFromMachineGUID(t *testing.T) {
	a, err := normalizeMachineGUID("a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	if err != nil {
		t.Fatal(err)
	}
	b, err := normalizeMachineGUID(" {A1B2C3D4-E5F6-7890-ABCD-EF1234567890} ")
	if err != nil {
		t.Fatal(err)
	}
	idA := DeviceIDFromUUID(a, "dev.hehehai.refto/salt")
	idB := DeviceIDFromUUID(b, "dev.hehehai.refto/salt")
	if len(idA) != 64 || idA != idB {
		t.Fatalf("unstable device ID: %q vs %q", idA, idB)
	}
	if other := DeviceIDFromUUID(a, "dev.hehehai.other/salt"); other == idA {
		t.Fatal("different salts produced the same device ID")
	}
}
