package smc

import (
	"errors"
	"math"
	"testing"
)

func powerKeys(t *testing.T) []fakeKey {
	t.Helper()
	return []fakeKey{
		{"AC-W", "si8", mustHex(t, "02")},
		{"PDTR", "flt", mustHex(t, "d0dbf841")},
		{"PSTR", "sp87", mustHex(t, "0d65")},
		{"NANK", "flt", mustHex(t, "0000c07f")},
	}
}

func newScanned(t *testing.T, f *fakePort) *Reader {
	t.Helper()
	r := NewReader(f)
	if err := r.Scan(); err != nil {
		t.Fatal(err)
	}
	return r
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.0001 }

func TestReadCached(t *testing.T) {
	f := &fakePort{keys: powerKeys(t)}
	r := newScanned(t, f)
	for range 2 {
		v, err := r.Read("PDTR", "flt")
		if err != nil || !near(v, 31.1073) {
			t.Fatalf("PDTR = %v, %v", v, err)
		}
	}
	if f.counts != 1 {
		t.Errorf("%d scans, want 1 (the initial one)", f.counts)
	}
}

func TestReadStaleCacheRescans(t *testing.T) {
	f := &fakePort{keys: powerKeys(t)}
	r := newScanned(t, f)
	// Firmware moved the keys: PDTR is no longer at index 1.
	k := f.keys
	f.keys = []fakeKey{k[0], k[2], k[3], k[1]}
	v, err := r.Read("PDTR", "flt")
	if err != nil || !near(v, 31.1073) {
		t.Fatalf("PDTR = %v, %v", v, err)
	}
	if f.counts != 2 {
		t.Errorf("%d scans, want 2", f.counts)
	}
}

func TestReadStaleIndexPastEnd(t *testing.T) {
	f := &fakePort{keys: powerKeys(t)}
	r := newScanned(t, f)
	f.keys = []fakeKey{f.keys[2]} // fewer keys: PSTR's cached index 2 is now invalid
	v, err := r.Read("PSTR", "sp87")
	if err != nil || !near(v, 26.7891) {
		t.Fatalf("PSTR = %v, %v", v, err)
	}
}

func TestReadMissingKey(t *testing.T) {
	f := &fakePort{keys: powerKeys(t)}
	r := newScanned(t, f)
	for i := range 2 {
		if _, err := r.Read("ID0R", "flt"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err %v, want ErrNotFound", err)
		}
		if want := 2 + i; f.counts != want {
			t.Errorf("after read %d: %d scans, want %d (one rescan per read)", i+1, f.counts, want)
		}
	}
}

func TestHas(t *testing.T) {
	f := &fakePort{keys: powerKeys(t)}
	r := NewReader(f)
	if r.Has("PDTR") {
		t.Error("Has(PDTR) before any scan")
	}
	if err := r.Scan(); err != nil {
		t.Fatal(err)
	}
	if !r.Has("PDTR") || !r.Has("AC-W") {
		t.Error("Has misses a scanned key")
	}
	if r.Has("ID0R") {
		t.Error("Has(ID0R): not on this machine")
	}
	if f.counts != 1 {
		t.Errorf("%d scans, want 1: Has doesn't rescan", f.counts)
	}
}

func TestReadNaN(t *testing.T) {
	r := newScanned(t, &fakePort{keys: powerKeys(t)})
	if _, err := r.Read("NANK", "flt"); !errors.Is(err, ErrNotFinite) {
		t.Errorf("err %v, want ErrNotFinite", err)
	}
}

func TestReadTypeMismatch(t *testing.T) {
	r := newScanned(t, &fakePort{keys: powerKeys(t)})
	if _, err := r.Read("PSTR", "flt"); !errors.Is(err, ErrTypeMismatch) {
		t.Errorf("err %v, want ErrTypeMismatch", err)
	}
}

func TestReadMovedIndex(t *testing.T) {
	f := &fakePort{keys: powerKeys(t)}
	r := newScanned(t, f)
	f.onData = func() { f.selected = 0 } // someone else writes key_at_index
	if v, err := r.Read("PDTR", "flt"); !errors.Is(err, ErrMoved) {
		t.Errorf("got %v, %v, want ErrMoved", v, err)
	}
}

func TestDump(t *testing.T) {
	f := &fakePort{keys: powerKeys(t)}
	r := NewReader(f)
	var got []Entry
	if err := r.Dump(func(e Entry) { got = append(got, e) }); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(f.keys) {
		t.Fatalf("%d entries, want %d", len(got), len(f.keys))
	}
	for i, e := range got {
		k := f.keys[i]
		if e.Index != i || e.Name != k.name || e.Type != k.typ || string(e.Data) != string(k.data) || e.Err != nil {
			t.Errorf("entry %d = %+v, want %+v", i, e, k)
		}
	}
}

type deniedPort struct{ fakePort }

func (d *deniedPort) Select(int) error { return errors.New("permission denied") }

func TestDumpNotRoot(t *testing.T) {
	r := NewReader(&deniedPort{fakePort{keys: powerKeys(t)}})
	rows := 0
	if err := r.Dump(func(Entry) { rows++ }); err == nil {
		t.Error("Dump with no write access to key_at_index: no error")
	}
	if rows != 0 {
		t.Errorf("%d rows printed before failing, want 0", rows)
	}
}

func TestDumpMovedIndex(t *testing.T) {
	f := &fakePort{keys: powerKeys(t)}
	r := NewReader(f)
	f.onData = func() { f.selected = 0 } // a running exporter selects another key
	var got []Entry
	if err := r.Dump(func(e Entry) { got = append(got, e) }); err != nil {
		t.Fatal(err)
	}
	for _, e := range got[1:] { // index 0 is where the other writer points, so it reads fine
		if !errors.Is(e.Err, ErrMoved) {
			t.Errorf("entry %d (%s): err %v, want ErrMoved", e.Index, e.Name, e.Err)
		}
	}
}
