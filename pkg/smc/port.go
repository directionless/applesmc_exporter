// Package smc reads Apple SMC keys through the Linux applesmc driver's raw
// key interface in sysfs.
//
// The driver (drivers/hwmon/applesmc.c, the same in v5.13 and mainline)
// has no lookup by key name. You write an index to key_at_index, then read
// key_at_index_name, key_at_index_type and key_at_index_data, which all
// answer for the selected index. That index is one global in the driver,
// with no lock around it, so anyone else writing key_at_index can move it
// between our write and our reads.
package smc

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Port is the driver's key interface: select an index, then read the key
// at it. Not safe for concurrent use; Reader serializes access.
type Port interface {
	Count() (int, error)    // number of keys
	Select(index int) error // choose the key the other methods read
	Name() (string, error)  // four-character key name
	Type() (string, error)  // type, trailing spaces trimmed ("ui8 " → "ui8")
	Data() ([]byte, error)  // the raw bytes
}

// DefaultDir is where the applesmc platform device lives: device
// "applesmc", id 0x300 (its data port) = 768.
const DefaultDir = "/sys/devices/platform/applesmc.768"

// Sysfs is the Port for the applesmc driver's sysfs files in Dir.
type Sysfs struct {
	Dir string
}

func (s Sysfs) read(name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(s.Dir, name))
}

func (s Sysfs) text(name string) (string, error) {
	b, err := s.read(name)
	return strings.TrimRight(string(b), " \n"), err
}

// Count reads key_count.
func (s Sysfs) Count() (int, error) {
	t, err := s.text("key_count")
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(t)
	if err != nil {
		return 0, fmt.Errorf("key_count %q: %w", t, err)
	}
	return n, nil
}

// Select writes index to key_at_index. The driver refuses an index past
// key_count with EINVAL, and the file is writable only by root.
func (s Sysfs) Select(index int) error {
	f, err := os.OpenFile(filepath.Join(s.Dir, "key_at_index"), os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	_, err = f.WriteString(strconv.Itoa(index))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// Name reads key_at_index_name.
func (s Sysfs) Name() (string, error) { return s.text("key_at_index_name") }

// Type reads key_at_index_type.
func (s Sysfs) Type() (string, error) { return s.text("key_at_index_type") }

// Data reads key_at_index_data: raw bytes, exactly the key's length, not
// trimmed. Each read is an SMC transaction.
func (s Sysfs) Data() ([]byte, error) { return s.read("key_at_index_data") }
