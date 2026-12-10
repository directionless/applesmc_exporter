package smc

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
)

var (
	// ErrUnknownType: no decoder for this SMC type.
	ErrUnknownType = errors.New("no decoder for this SMC type")
	// ErrLength: the data isn't the size the type needs.
	ErrLength = errors.New("data length doesn't match the type")
)

// A decoder turns a key's raw bytes into a number. size is the byte count
// the type needs.
type decoder struct {
	size   int
	decode func([]byte) float64
}

// decoders by SMC type, with the trailing spaces of the type trimmed
// ("ui8 " is "ui8"). flt and sp87 are what the power keys use, checked on
// macbook1-3 (2026-12-09); flt is little-endian, unlike the other types,
// which are big-endian. The rest are for -dump.
var decoders = map[string]decoder{
	"flt": {4, func(b []byte) float64 { return float64(math.Float32frombits(binary.LittleEndian.Uint32(b))) }},
	// spXY: signed fixed point, X integer bits and Y fraction bits.
	"sp87": {2, func(b []byte) float64 { return float64(int16(binary.BigEndian.Uint16(b))) / 128 }},
	"sp78": {2, func(b []byte) float64 { return float64(int16(binary.BigEndian.Uint16(b))) / 256 }},
	"ui8":  {1, func(b []byte) float64 { return float64(b[0]) }},
	"ui16": {2, func(b []byte) float64 { return float64(binary.BigEndian.Uint16(b)) }},
	"ui32": {4, func(b []byte) float64 { return float64(binary.BigEndian.Uint32(b)) }},
	"si8":  {1, func(b []byte) float64 { return float64(int8(b[0])) }},
	"si16": {2, func(b []byte) float64 { return float64(int16(binary.BigEndian.Uint16(b))) }},
}

// fixedPoint decodes the rest of the 16-bit fixed-point family by its
// name: "fp" unsigned, "sp" signed (sign bit included in the 16), then X
// integer and Y fraction bits as hex digits: fpe2 (fan rpm) is 14.2, fp1f
// is 1.15, sp4b is 4.11. For -dump.
func fixedPoint(typ string) (decoder, bool) {
	if len(typ) != 4 || (typ[:2] != "fp" && typ[:2] != "sp") {
		return decoder{}, false
	}
	x, xerr := strconv.ParseUint(typ[2:3], 16, 8)
	y, yerr := strconv.ParseUint(typ[3:4], 16, 8)
	signed := typ[0] == 's'
	bits := x + y
	if signed {
		bits++
	}
	if xerr != nil || yerr != nil || bits != 16 {
		return decoder{}, false
	}
	scale := float64(uint32(1) << y)
	raw := decoders["ui16"].decode
	if signed {
		raw = decoders["si16"].decode
	}
	return decoder{2, func(b []byte) float64 { return raw(b) / scale }}, true
}

// Decode turns a key's raw bytes into a number, by the key's type. It
// doesn't reject NaN or infinities; Reader.Read does.
func Decode(typ string, b []byte) (float64, error) {
	d, ok := decoders[typ]
	if !ok {
		d, ok = fixedPoint(typ)
	}
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrUnknownType, typ)
	}
	if len(b) != d.size {
		return 0, fmt.Errorf("%w: %s needs %d bytes, got %d", ErrLength, typ, d.size, len(b))
	}
	return d.decode(b), nil
}
