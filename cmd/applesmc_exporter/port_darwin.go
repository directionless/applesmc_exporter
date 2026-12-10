//go:build cgo

package main

import (
	"io"

	"github.com/directionless/applesmc_exporter/pkg/smc"
)

// defaultSMCPath is empty: on macOS the SMC is the AppleSMC IOKit service.
const defaultSMCPath = ""

func openNative() (smc.Port, io.Closer, string, error) {
	p, err := smc.OpenIOKit()
	if err != nil {
		return nil, nil, "", err
	}
	return p, p, "an Intel Mac? Apple Silicon has a different SMC", nil
}
