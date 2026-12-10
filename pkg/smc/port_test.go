package smc

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, dir, name string, b []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// A temp dir can't model key_at_index switching what the other files
// return; that's the fake in fake_test.go. This checks paths and parsing.
func TestSysfs(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "key_count", []byte("3\n"))
	writeFile(t, dir, "key_at_index", []byte("0\n"))
	writeFile(t, dir, "key_at_index_name", []byte("AC-W\n"))
	writeFile(t, dir, "key_at_index_type", []byte("ui8 \n"))
	data := []byte{0x0a, 0x00, 0x41, 0x0a} // raw bytes that happen to end in "\n"
	writeFile(t, dir, "key_at_index_data", data)

	p := Sysfs{Dir: dir}
	if n, err := p.Count(); err != nil || n != 3 {
		t.Errorf("Count = %d, %v", n, err)
	}
	if err := p.Select(2); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "key_at_index")); string(bytes.TrimSpace(b)) != "2" {
		t.Errorf("key_at_index = %q, want 2", b)
	}
	if n, err := p.Name(); err != nil || n != "AC-W" {
		t.Errorf("Name = %q, %v", n, err)
	}
	if ty, err := p.Type(); err != nil || ty != "ui8" {
		t.Errorf("Type = %q, %v", ty, err)
	}
	if b, err := p.Data(); err != nil || !bytes.Equal(b, data) {
		t.Errorf("Data = %x, %v, want %x", b, err, data)
	}
}

func TestSysfsMissing(t *testing.T) {
	p := Sysfs{Dir: filepath.Join(t.TempDir(), "nope")}
	if _, err := p.Count(); err == nil {
		t.Error("Count on a missing dir: no error")
	}
	if err := p.Select(0); err == nil {
		t.Error("Select on a missing dir: no error")
	}
}
