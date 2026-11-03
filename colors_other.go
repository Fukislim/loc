//go:build !windows

package main

import "io"

// enableColors reports whether colors will show; terminals outside Windows
// handle escape codes without setup.
func enableColors(io.Writer) bool { return true }
