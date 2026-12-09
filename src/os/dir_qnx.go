// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package os

import "syscall"

// initDirRead primes the syscall-layer directory stream from the file's path.
// QNX fdopendir(3) only succeeds on descriptors opened with O_DIRECTORY.
// The syscall.Open wrapper injects O_DIRECTORY for plain read-only opens, so
// most os.Open directory descriptors are fine, but open paths that bypass the
// injection (O_RDWR/O_WRONLY opens of a directory) leave fdopendir(fd) unable
// to work; seeding the stream from the path (reopen with O_DIRECTORY) lets
// Getdirentries read the directory correctly in every case.
func (f *File) initDirRead() {
	// Best effort: if this fails Getdirentries falls back to fdopendir(fd).
	_ = syscall.SetDirStream(f.pfd.Sysfd, f.name)
}
