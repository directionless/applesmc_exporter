//go:build !(darwin && cgo)

package main

import (
	"errors"
	"io"

	"github.com/directionless/applesmc_exporter/pkg/smc"
)

// defaultSMCPath is the Linux applesmc driver's sysfs directory.
const defaultSMCPath = smc.DefaultDir

func openNative() (smc.Port, io.Closer, string, error) {
	return nil, nil, "", errors.New("empty -smc-path: reading the SMC without sysfs needs macOS, built with cgo")
}
