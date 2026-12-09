// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package os

import "syscall"

func hostname() (name string, err error) {
	n, err := syscall.Confstr(syscall.CS_HOSTNAME, nil)
	if err != nil {
		return "", err
	}

	buf := make([]byte, n+1)
	n, err = syscall.Confstr(syscall.CS_HOSTNAME, buf)
	if err != nil {
		return "", err
	}
	if n > len(buf) {
		panic("hostname buffer too short")
	}

	// confstr NUL-terminates the stored string; drop a trailing NUL if present.
	if n > 0 && buf[n-1] == 0 {
		n--
	}
	return string(buf[:n]), nil
}
