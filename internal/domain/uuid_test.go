package domain

import (
	"encoding/json"
	"testing"
)

func TestUUIDMSSQLMixedEndianScan(t *testing.T) {
	raw := []byte{
		0x78, 0x56, 0x34, 0x12,
		0xBC, 0x9A,
		0xF0, 0xDE,
		0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88,
	}
	var u UUID
	if err := u.Scan(raw); err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	want := "12345678-9abc-def0-1122-334455667788"
	if u.String() != want {
		t.Fatalf("got %s, want %s", u.String(), want)
	}

	val, err := u.Value()
	if err != nil {
		t.Fatalf("Value failed: %v", err)
	}
	if val != want {
		t.Fatalf("Value got %v, want %s", val, want)
	}

	encoded, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("MarshalJSON failed: %v", err)
	}
	var decoded UUID
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("UnmarshalJSON failed: %v", err)
	}
	if decoded != u {
		t.Fatalf("JSON roundtrip mismatch: got %s, want %s", decoded, u)
	}
}
