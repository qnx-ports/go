// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package syscall_test

import (
	"testing"
	"unsafe"
)

// direntLayout mirrors the QNX 8 struct dirent prefix (from
// <dirent.h>: ino_t d_ino; off_t d_offset; _Int16t d_reclen;
// _Int16t d_namelen; char d_name[]). Getdirentries' emulation in
// syscall_qnx.go hardcodes hdrlen = 20 as offsetof(d_name); this test
// pins that constant against the measured header layout.
type direntLayout struct {
	DIno     uint64
	DOffset  uint64
	DReclen  uint16
	DNamelen uint16
	DName    [1]byte
}

func TestDirentHdrlen(t *testing.T) {
	if got := unsafe.Offsetof(direntLayout{}.DName); got != 20 {
		t.Fatalf("offsetof(dirent, d_name) = %d, but syscall.Getdirentries assumes 20; update hdrlen in syscall_qnx.go", got)
	}
}
