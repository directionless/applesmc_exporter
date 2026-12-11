package smc

import (
	"errors"
	"fmt"
	"math"
	"sync"
)

var (
	// ErrNotFound: no key of that name, even after a rescan.
	ErrNotFound = errors.New("key not found")
	// ErrTypeMismatch: the key's type isn't the one asked for, so its bytes
	// mean something else.
	ErrTypeMismatch = errors.New("key has a different type")
	// ErrMoved: someone else wrote key_at_index while we were reading.
	ErrMoved = errors.New("key_at_index moved during the read")
	// ErrNotFinite: the key decoded to NaN or an infinity.
	ErrNotFinite = errors.New("value is not finite")
)

// Reader reads keys by name. The driver only reads by index, and a full
// scan of 800-900 keys took 0.8-1.6 s on the MacBooks (the driver caches
// names after the first one), so Reader keeps a name → index cache, checks
// the name at the cached index on every read, and rescans when it's wrong.
// A mutex serializes all access, since the selected index is global state.
type Reader struct {
	mu    sync.Mutex
	port  Port
	index map[string]int
}

// NewReader returns a Reader with an empty cache; Scan fills it.
func NewReader(p Port) *Reader {
	return &Reader{port: p, index: map[string]int{}}
}

// Scan reads every key's name and rebuilds the cache.
func (r *Reader) Scan() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rescan()
}

func (r *Reader) rescan() error {
	n, err := r.port.Count()
	if err != nil {
		return fmt.Errorf("key count: %w", err)
	}
	index := make(map[string]int, n)
	for i := range n {
		if err := r.port.Select(i); err != nil {
			return fmt.Errorf("select %d: %w", i, err)
		}
		name, err := r.port.Name()
		if err != nil {
			return fmt.Errorf("name at %d: %w", i, err)
		}
		index[name] = i
	}
	r.index = index
	return nil
}

// Has reports whether the last scan found key. It doesn't rescan: it's for
// learning, once at startup, which keys this machine has at all.
func (r *Reader) Has(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.index[key]
	return ok
}

// Read returns the value of key, which must have type typ. Any failure
// returns an error and no value: the caller leaves the key out.
func (r *Reader) Read(key, typ string) (float64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.selectKey(key); err != nil {
		return 0, err
	}
	t, err := r.port.Type()
	if err != nil {
		return 0, fmt.Errorf("%s type: %w", key, err)
	}
	if t != typ {
		return 0, fmt.Errorf("%w: %s is %q, want %q", ErrTypeMismatch, key, t, typ)
	}
	data, err := r.port.Data()
	if err != nil {
		return 0, fmt.Errorf("%s data: %w", key, err)
	}
	// Check the name again: if another writer moved the index between our
	// select and the data read, the data may be another key's.
	if err := r.checkName(key); err != nil {
		return 0, err
	}
	v, err := Decode(typ, data)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%w: %s = %v", ErrNotFinite, key, v)
	}
	return v, nil
}

// selectKey selects key's index: the cached one if the name there still
// matches, else after one rescan.
func (r *Reader) selectKey(key string) error {
	if i, ok := r.index[key]; ok && r.port.Select(i) == nil && r.checkName(key) == nil {
		return nil
	}
	if err := r.rescan(); err != nil {
		return err
	}
	i, ok := r.index[key]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, key)
	}
	if err := r.port.Select(i); err != nil {
		return fmt.Errorf("select %s at %d: %w", key, i, err)
	}
	return r.checkName(key)
}

func (r *Reader) checkName(key string) error {
	name, err := r.port.Name()
	if err != nil {
		return fmt.Errorf("%s name: %w", key, err)
	}
	if name != key {
		return fmt.Errorf("%w: wanted %s, found %s", ErrMoved, key, name)
	}
	return nil
}

// Entry is one key as Dump reads it. Err is the first thing that failed;
// the fields read before it are filled in.
type Entry struct {
	Index      int
	Name, Type string
	Data       []byte
	Err        error
}

// Dump reads every key, in index order, and calls fn for each, holding the
// lock throughout. It fails before calling fn if it can't select a key at
// all (not root). An entry whose index another writer moved mid-read (a
// running exporter, say) gets ErrMoved, so its data isn't shown under the
// wrong name.
func (r *Reader) Dump(fn func(Entry)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, err := r.port.Count()
	if err != nil {
		return fmt.Errorf("key count: %w", err)
	}
	if n > 0 {
		if err := r.port.Select(0); err != nil {
			return fmt.Errorf("select 0: %w", err)
		}
	}
	for i := range n {
		e := Entry{Index: i}
		e.Err = r.port.Select(i)
		if e.Err == nil {
			e.Name, e.Err = r.port.Name()
		}
		if e.Err == nil {
			e.Type, e.Err = r.port.Type()
		}
		if e.Err == nil {
			e.Data, e.Err = r.port.Data()
		}
		if e.Err == nil {
			e.Err = r.checkName(e.Name)
		}
		fn(e)
	}
	return nil
}
