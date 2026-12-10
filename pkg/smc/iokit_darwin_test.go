//go:build darwin && cgo

package smc

import "testing"

// Needs an Intel Mac; skips elsewhere (Apple Silicon has no such service,
// CI runs on Linux).
func TestIOKitOnHardware(t *testing.T) {
	p, err := OpenIOKit()
	if err != nil {
		t.Skipf("no AppleSMC here: %v", err)
	}
	t.Cleanup(func() { _ = p.Close() })
	r := NewReader(p)
	n, err := p.Count()
	if err != nil || n == 0 {
		t.Fatalf("Count = %d, %v", n, err)
	}
	v, err := r.Read("#KEY", "ui32")
	if err != nil || int(v) != n {
		t.Fatalf(`Read("#KEY") = %v, %v; want %d`, v, err, n)
	}
}
