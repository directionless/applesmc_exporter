package smc

import "errors"

type fakeKey struct {
	name, typ string
	data      []byte
}

// fakePort is an in-memory SMC: Select picks a key, the rest read it.
type fakePort struct {
	keys     []fakeKey
	selected int
	counts   int    // Count calls: one per full scan
	onData   func() // runs inside Data, to play another writer
}

func (f *fakePort) Count() (int, error) { f.counts++; return len(f.keys), nil }

func (f *fakePort) Select(i int) error {
	if i < 0 || i >= len(f.keys) {
		return errors.New("invalid argument") // the driver's EINVAL
	}
	f.selected = i
	return nil
}

func (f *fakePort) Name() (string, error) { return f.keys[f.selected].name, nil }
func (f *fakePort) Type() (string, error) { return f.keys[f.selected].typ, nil }

func (f *fakePort) Data() ([]byte, error) {
	d := append([]byte(nil), f.keys[f.selected].data...)
	if f.onData != nil {
		f.onData()
	}
	return d, nil
}
