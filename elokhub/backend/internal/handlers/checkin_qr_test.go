package handlers

import (
	"strings"
	"testing"
	"time"
)

func TestCheckinQRWindowsAndGrace(t *testing.T) {
	anchor := time.Date(2027, 1, 2, 7, 0, 0, 0, time.UTC)
	cfg := checkinQRConfig{
		secret:   []byte("unit-test-secret"),
		anchorMs: anchor.UnixMilli(),
		duration: 15 * time.Minute,
	}

	first := cfg.current(anchor.Add(1 * time.Minute))
	if len(first.Code) != checkinCodeLength {
		t.Fatalf("code length = %d", len(first.Code))
	}
	if !first.ExpiresAt.Equal(anchor.Add(15 * time.Minute)) {
		t.Fatalf("first window expires at %v", first.ExpiresAt)
	}

	// Same window: same code, accepted, case-insensitive.
	if cfg.current(anchor.Add(14*time.Minute)).Code != first.Code {
		t.Fatalf("code changed inside its 15-minute window")
	}
	if ok, _ := cfg.validate(strings.ToLower(first.Code), anchor.Add(14*time.Minute)); !ok {
		t.Fatalf("current code rejected")
	}

	// Next window: new code; the old one is still accepted for the 2-minute grace.
	second := cfg.current(anchor.Add(16 * time.Minute))
	if second.Code == first.Code {
		t.Fatalf("code did not rotate after 15 minutes")
	}
	if ok, until := cfg.validate(first.Code, anchor.Add(16*time.Minute)); !ok || !until.Equal(anchor.Add(17*time.Minute)) {
		t.Fatalf("previous code should be valid until grace end, ok=%v until=%v", ok, until)
	}
	if ok, _ := cfg.validate(first.Code, anchor.Add(17*time.Minute+time.Second)); ok {
		t.Fatalf("previous code accepted after grace period")
	}
	// Two windows old: rejected.
	if ok, _ := cfg.validate(first.Code, anchor.Add(31*time.Minute)); ok {
		t.Fatalf("code from two windows ago accepted")
	}

	// A different secret ("Ganti QR Sekarang") invalidates the code.
	other := cfg
	other.secret = []byte("rotated-secret")
	if ok, _ := other.validate(first.Code, anchor.Add(1*time.Minute)); ok {
		t.Fatalf("code accepted under a rotated secret")
	}

	if parseCheckinQRMinutes("") != 15 || parseCheckinQRMinutes("abc") != 15 || parseCheckinQRMinutes("2") != 15 || parseCheckinQRMinutes("20") != 20 {
		t.Fatalf("parseCheckinQRMinutes defaults wrong")
	}
}
