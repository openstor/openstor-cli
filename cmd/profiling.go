// Copyright 2026 OpenStor contributors. Licensed under the Apache License, Version 2.0.

package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"

	pb "github.com/cheggaaa/pb/v3"
	"github.com/cheggaaa/pb/v3/termutil"
)

func formatBytes(value int64) string {
	return pb.New64(0).Set(pb.Bytes, true).Format(value)
}

func terminalWidth() (int, error) {
	return termutil.TerminalWidth()
}

// startProfile starts the requested runtime profile and returns a function
// that flushes and closes the profile file. Empty mode disables profiling.
func startProfile(mode, dir string) (func(), error) {
	if mode == "" {
		return nil, nil
	}
	switch mode {
	case "cpu", "mem", "block":
	default:
		return nil, fmt.Errorf("unsupported profile mode %q", mode)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	name := mode + ".pprof"
	file, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		return nil, err
	}
	closeFile := func() {
		_ = file.Close()
	}
	switch mode {
	case "cpu":
		if err := pprof.StartCPUProfile(file); err != nil {
			closeFile()
			return nil, err
		}
		return func() {
			pprof.StopCPUProfile()
			closeFile()
		}, nil
	case "mem":
		previous := runtime.MemProfileRate
		runtime.MemProfileRate = 4096
		return func() {
			if profile := pprof.Lookup("heap"); profile != nil {
				_ = profile.WriteTo(file, 0)
			}
			closeFile()
			runtime.MemProfileRate = previous
		}, nil
	case "block":
		runtime.SetBlockProfileRate(1)
		return func() {
			if profile := pprof.Lookup("block"); profile != nil {
				_ = profile.WriteTo(file, 0)
			}
			closeFile()
			runtime.SetBlockProfileRate(0)
		}, nil
	}
	closeFile()
	return nil, errors.New("unreachable profile mode")
}
