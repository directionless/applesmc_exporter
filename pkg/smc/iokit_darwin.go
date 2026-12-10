//go:build darwin && cgo

package smc

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <IOKit/IOKitLib.h>
#include <string.h>

// The AppleSMC user client's one struct, in and out (80 bytes). The layout
// is Apple's, as smcFanControl and every SMC tool since repeat it.
typedef struct {
	uint32_t key;
	struct { char major, minor, build, reserved; uint16_t release; } vers;
	struct { uint16_t version, length; uint32_t cpuPLimit, gpuPLimit, memPLimit; } pLimitData;
	struct { uint32_t dataSize, dataType; char dataAttributes; } keyInfo;
	char result, status, data8;
	uint32_t data32;
	unsigned char bytes[32];
} smcParam;

enum {
	kSMCUserClient = 2,  // IOConnectCallStructMethod selector
	kSMCReadKey    = 5,  // data8 commands
	kSMCGetKeyFromIndex = 8,
	kSMCGetKeyInfo = 9,
};

static kern_return_t smcOpen(io_connect_t *conn) {
	io_service_t svc = IOServiceGetMatchingService(MACH_PORT_NULL, // the default main port; kIOMasterPortDefault is deprecated and kIOMainPortDefault is 12.0+
		 IOServiceMatching("AppleSMC"));
	if (!svc) return kIOReturnNotFound;
	kern_return_t r = IOServiceOpen(svc, mach_task_self(), 0, conn);
	IOObjectRelease(svc);
	return r;
}

static kern_return_t smcCall(io_connect_t conn, smcParam *in, smcParam *out) {
	size_t outSize = sizeof(smcParam);
	memset(out, 0, sizeof(smcParam));
	kern_return_t r = IOConnectCallStructMethod(conn, kSMCUserClient, in, sizeof(smcParam), out, &outSize);
	if (r != kIOReturnSuccess) return r;
	return out->result == 0 ? kIOReturnSuccess : kIOReturnError;
}

static kern_return_t smcKeyAt(io_connect_t conn, uint32_t index, uint32_t *key) {
	smcParam in, out;
	memset(&in, 0, sizeof in);
	in.data8 = kSMCGetKeyFromIndex;
	in.data32 = index;
	kern_return_t r = smcCall(conn, &in, &out);
	*key = out.key;
	return r;
}

static kern_return_t smcInfo(io_connect_t conn, uint32_t key, uint32_t *size, uint32_t *type) {
	smcParam in, out;
	memset(&in, 0, sizeof in);
	in.key = key;
	in.data8 = kSMCGetKeyInfo;
	kern_return_t r = smcCall(conn, &in, &out);
	*size = out.keyInfo.dataSize;
	*type = out.keyInfo.dataType;
	return r;
}

static kern_return_t smcRead(io_connect_t conn, uint32_t key, uint32_t size, unsigned char *buf) {
	smcParam in, out;
	memset(&in, 0, sizeof in);
	in.key = key;
	in.keyInfo.dataSize = size;
	in.data8 = kSMCReadKey;
	kern_return_t r = smcCall(conn, &in, &out);
	memcpy(buf, out.bytes, size);
	return r;
}
*/
import "C"

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unsafe"
)

// IOKit is the Port for macOS: the AppleSMC kernel driver's user client,
// which needs no root. Unlike the Linux driver, it looks keys up by name
// and has no shared selected index, so nothing can move it under us; the
// selected index here is ours alone. Close it when done.
type IOKit struct {
	conn  C.io_connect_t
	index int
	key   uint32 // the key at index, once Name has looked it up; 0 before
}

// OpenIOKit connects to the AppleSMC service.
func OpenIOKit() (*IOKit, error) {
	var conn C.io_connect_t
	if r := C.smcOpen(&conn); r != C.KERN_SUCCESS {
		return nil, fmt.Errorf("opening AppleSMC: kern_return 0x%x", uint32(r))
	}
	return &IOKit{conn: conn}, nil
}

// Close releases the connection.
func (s *IOKit) Close() error {
	if r := C.IOServiceClose(s.conn); r != C.KERN_SUCCESS {
		return fmt.Errorf("closing AppleSMC: kern_return 0x%x", uint32(r))
	}
	return nil
}

func fourCC(s string) uint32 { return binary.BigEndian.Uint32([]byte(s)) }

func fromFourCC(v uint32) string {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return string(b[:])
}

// Count reads the #KEY key: the number of keys, ui32.
func (s *IOKit) Count() (int, error) {
	b, err := s.read(fourCC("#KEY"))
	if err != nil {
		return 0, fmt.Errorf("#KEY: %w", err)
	}
	if len(b) != 4 {
		return 0, fmt.Errorf("#KEY is %d bytes, want 4", len(b))
	}
	return int(binary.BigEndian.Uint32(b)), nil
}

// Select chooses the key the other methods read.
func (s *IOKit) Select(index int) error {
	if index < 0 {
		return fmt.Errorf("index %d", index)
	}
	s.index, s.key = index, 0
	return nil
}

func (s *IOKit) selected() (uint32, error) {
	if s.key != 0 {
		return s.key, nil
	}
	var k C.uint32_t
	if r := C.smcKeyAt(s.conn, C.uint32_t(s.index), &k); r != C.KERN_SUCCESS {
		return 0, fmt.Errorf("key at %d: kern_return 0x%x", s.index, uint32(r))
	}
	s.key = uint32(k)
	return s.key, nil
}

// Name is the selected key's four characters.
func (s *IOKit) Name() (string, error) {
	k, err := s.selected()
	return fromFourCC(k), err
}

func (s *IOKit) info(key uint32) (size int, typ string, err error) {
	var sz, t C.uint32_t
	if r := C.smcInfo(s.conn, C.uint32_t(key), &sz, &t); r != C.KERN_SUCCESS {
		return 0, "", fmt.Errorf("%s info: kern_return 0x%x", fromFourCC(key), uint32(r))
	}
	return int(sz), strings.TrimRight(fromFourCC(uint32(t)), " "), nil
}

// Type is the selected key's type, trailing spaces trimmed as the Linux
// driver's are.
func (s *IOKit) Type() (string, error) {
	k, err := s.selected()
	if err != nil {
		return "", err
	}
	_, t, err := s.info(k)
	return t, err
}

// Data reads the selected key's bytes.
func (s *IOKit) Data() ([]byte, error) {
	k, err := s.selected()
	if err != nil {
		return nil, err
	}
	return s.read(k)
}

func (s *IOKit) read(key uint32) ([]byte, error) {
	size, _, err := s.info(key)
	if err != nil {
		return nil, err
	}
	if size > 32 {
		return nil, fmt.Errorf("%s is %d bytes, more than the 32 a read returns", fromFourCC(key), size)
	}
	buf := make([]byte, 32)
	if r := C.smcRead(s.conn, C.uint32_t(key), C.uint32_t(size), (*C.uchar)(unsafe.Pointer(&buf[0]))); r != C.KERN_SUCCESS {
		return nil, fmt.Errorf("%s read: kern_return 0x%x", fromFourCC(key), uint32(r))
	}
	return buf[:size], nil
}
