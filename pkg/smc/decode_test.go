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
		// The rest of the fixed-point family, by name. Sample bytes from a
		// MacBookPro13,2 on 2026-12-10.
		{"fpe2", "1388", 1250},        // F0Mn, fan minimum rpm
		{"fpe2", "6300", 6336},        // F0Mx, fan maximum rpm
		{"fp1f", "5ecb", 0.740570068}, // BTVS
		{"fp88", "0180", 1.5},
		{"sp4b", "f800", -1},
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
	for typ, data := range map[string]string{"flt": "000080", "sp87": "0d", "ui32": "0000b9", "fpe2": "13"} {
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

func TestDecodeNotFixedPoint(t *testing.T) {
	// Look like the family but aren't 16 bits, or aren't hex.
	for _, typ := range []string{"fp88x", "fp77", "sp88", "fpzz", "fp"} {
		if _, err := Decode(typ, []byte{0, 0}); !errors.Is(err, ErrUnknownType) {
			t.Errorf("%s: err %v, want ErrUnknownType", typ, err)
		}
	}
}
