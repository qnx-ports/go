// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package os

import (
	"errors"
	"internal/filepathlite"
	"internal/stringslite"
	"io"
)

// executable returns the path to the running executable.
//
// QNX procnto records the exec path in /proc/self/exefile. It is a
// regular, NUL-terminated file (not a symlink: readlink on it returns
// procfs metadata, and EBUSY once unlinked), so it must be read. The
// recorded path remains available after the executable has been
// unlinked, like /proc/self/exe on Linux.
func executable() (string, error) {
	f, err := Open("/proc/self/exefile")
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		return "", err
	}
	s := string(b)
	// The recorded path is NUL-terminated; trim at the terminator. Use
	// stringslite rather than strings: go/build's TestDependencies
	// forbids importing strings in os.
	if i := stringslite.IndexByte(s, 0); i >= 0 {
		s = s[:i]
	}
	if s == "" {
		return "", errors.New("empty /proc/self/exefile")
	}
	// procnto records the path as passed to exec; it may contain
	// "." or ".." elements.
	return filepathlite.Clean(s), nil
}
