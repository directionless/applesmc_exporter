package smc

import (
	"encoding/hex"
	"errors"
	"math"
	"testing"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDecode(t *testing.T) {
	for _, c := range []struct {
		typ, data string
		want      float64
	}{
		// Sample bytes read from macbook1-3 on 2026-12-09.
		{"flt", "d0dbf841", 31.1073}, // PDTR
		{"sp87", "0d65", 26.7891},    // PSTR
		{"flt", "000080bf", -1},      // negatives
		{"sp87", "ff80", -1},
		{"sp78", "5f00", 95},
		{"sp78", "ff00", -1},
		{"ui8", "07", 7},
		{"ui16", "5208", 21000},     // D2VR, mV
		{"ui32", "0000b9d4", 47572}, // ACPW
		{"si8", "ff", -1},
		{"si16", "fffe", -2},
	} {
		got, err := Decode(c.typ, mustHex(t, c.data))
		if err != nil {
			t.Errorf("%s %s: %v", c.typ, c.data, err)
			continue
		}
		if math.Abs(got-c.want) > 0.0001 {
			t.Errorf("%s %s = %v, want %v", c.typ, c.data, got, c.want)
		}
	}
}

func TestDecodeNaN(t *testing.T) {
	got, err := Decode("flt", mustHex(t, "0000c07f"))
	if err != nil || !math.IsNaN(got) {
		t.Errorf("got %v %v, want NaN and no error (the caller rejects non-finite values)", got, err)
	}
}

func TestDecodeWrongLength(t *testing.T) {
	for typ, data := range map[string]string{"flt": "000080", "sp87": "0d", "ui32": "0000b9"} {
		if _, err := Decode(typ, mustHex(t, data)); !errors.Is(err, ErrLength) {
			t.Errorf("%s %s: err %v, want ErrLength", typ, data, err)
		}
	}
}

func TestDecodeUnknownType(t *testing.T) {
	if _, err := Decode("ch8*", []byte("abcd")); !errors.Is(err, ErrUnknownType) {
		t.Errorf("err %v, want ErrUnknownType", err)
	}
}
