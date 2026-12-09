// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package unix

import "syscall"

var (
	unlinkatTrap   uintptr = syscall.SYS_UNLINKAT
	openatTrap     uintptr = syscall.SYS_OPENAT
	fstatatTrap    uintptr = syscall.SYS_FSTATAT
	readlinkatTrap uintptr = syscall.SYS_READLINKAT
	mkdiratTrap    uintptr = syscall.SYS_MKDIRAT
)

const (
	// Values from QNX SDP 8.0 target/qnx/usr/include/fcntl.h
	AT_EACCESS          = 0x0001
	AT_FDCWD            = -100
	AT_REMOVEDIR        = 0x0008
	AT_SYMLINK_FOLLOW   = 0x0004
	AT_SYMLINK_NOFOLLOW = 0x0002

	// Values from QNX SDP 8.0 target/qnx/usr/include/sys/stat.h
	UTIME_NOW  = 0x40000001
	UTIME_OMIT = 0x40000002
)
