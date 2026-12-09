// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package unix

import (
	"internal/abi"
	"syscall"
	"unsafe"
)

//go:cgo_import_dynamic libc_readlinkat readlinkat "libc.so.6"

func libc_readlinkat_trampoline()

func Readlinkat(dirfd int, path string, buf []byte) (int, error) {
	p0, err := syscall.BytePtrFromString(path)
	if err != nil {
		return 0, err
	}
	var p1 unsafe.Pointer
	if len(buf) > 0 {
		p1 = unsafe.Pointer(&buf[0])
	} else {
		p1 = unsafe.Pointer(&_zero)
	}
	n, _, errno := syscall_syscall6(abi.FuncPCABI0(libc_readlinkat_trampoline), uintptr(dirfd), uintptr(unsafe.Pointer(p0)), uintptr(p1), uintptr(len(buf)), 0, 0)
	if errno != 0 {
		return 0, errno
	}
	return int(n), nil
}

//go:cgo_import_dynamic libc_mkdirat mkdirat "libc.so.6"

func libc_mkdirat_trampoline()

func Mkdirat(dirfd int, path string, mode uint32) error {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, errno := syscall_syscall6(abi.FuncPCABI0(libc_mkdirat_trampoline), uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(mode), 0, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

//go:cgo_import_dynamic libc_fchmodat fchmodat "libc.so.6"

func libc_fchmodat_trampoline()

func Fchmodat(dirfd int, path string, mode uint32, flags int) error {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, errno := syscall_syscall6(abi.FuncPCABI0(libc_fchmodat_trampoline),
		uintptr(dirfd),
		uintptr(unsafe.Pointer(p)),
		uintptr(mode),
		uintptr(flags),
		0,
		0)
	if errno != 0 {
		return errno
	}
	return nil
}

//go:cgo_import_dynamic libc_fchownat fchownat "libc.so.6"

func libc_fchownat_trampoline()

func Fchownat(dirfd int, path string, uid, gid int, flags int) error {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, errno := syscall_syscall6(abi.FuncPCABI0(libc_fchownat_trampoline),
		uintptr(dirfd),
		uintptr(unsafe.Pointer(p)),
		uintptr(uid),
		uintptr(gid),
		uintptr(flags),
		0)
	if errno != 0 {
		return errno
	}
	return nil
}

//go:cgo_import_dynamic libc_renameat renameat "libc.so.6"

func libc_renameat_trampoline()

// Renameat is renameat(2).
func Renameat(olddirfd int, oldpath string, newdirfd int, newpath string) error {
	oldp, err := syscall.BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	newp, err := syscall.BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	_, _, errno := syscall_syscall6(abi.FuncPCABI0(libc_renameat_trampoline),
		uintptr(olddirfd),
		uintptr(unsafe.Pointer(oldp)),
		uintptr(newdirfd),
		uintptr(unsafe.Pointer(newp)),
		0,
		0)
	if errno != 0 {
		return errno
	}
	return nil
}

//go:cgo_import_dynamic libc_linkat linkat "libc.so.6"

func libc_linkat_trampoline()

// Linkat is linkat(2).
func Linkat(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
	oldp, err := syscall.BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	newp, err := syscall.BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	_, _, errno := syscall_syscall6(abi.FuncPCABI0(libc_linkat_trampoline),
		uintptr(olddirfd),
		uintptr(unsafe.Pointer(oldp)),
		uintptr(newdirfd),
		uintptr(unsafe.Pointer(newp)),
		uintptr(flags),
		0)
	if errno != 0 {
		return errno
	}
	return nil
}

//go:cgo_import_dynamic libc_symlinkat symlinkat "libc.so.6"

func libc_symlinkat_trampoline()

// Symlinkat is symlinkat(2).
func Symlinkat(oldpath string, newdirfd int, newpath string) error {
	oldp, err := syscall.BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	newp, err := syscall.BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	_, _, errno := syscall_syscall6(abi.FuncPCABI0(libc_symlinkat_trampoline),
		uintptr(unsafe.Pointer(oldp)),
		uintptr(newdirfd),
		uintptr(unsafe.Pointer(newp)),
		0,
		0,
		0)
	if errno != 0 {
		return errno
	}
	return nil
}

// Openat is openat(2), qualified for QNX's dirfd rule.
//
// QNX libc resolves the path argument of the *at(2) family relative to
// dirfd only when that descriptor was itself opened with O_DIRECTORY;
// a descriptor for the same directory opened without it fails with
// ENOTDIR. Callers in os pass through descriptors that are plain
// O_RDONLY opens (os.Root traversal, rootless *at use), so for
// read-only opens we request O_DIRECTORY up front and retry without
// it if the target turns out not to be a directory, mirroring the
// policy syscall.Open applies on QNX. AT_FDCWD resolves against the
// working directory and needs no qualification. The exported
// syscall.Openat wrapper provides the EINTR restarts.
func Openat(dirfd int, path string, flags int, mode uint32) (int, error) {
	if dirfd != AT_FDCWD && flags&(syscall.O_CREAT|syscall.O_TRUNC|syscall.O_EXCL|syscall.O_WRONLY|syscall.O_RDWR|syscall.O_APPEND) == 0 && flags&syscall.O_DIRECTORY == 0 {
		fd, err := syscall.Openat(dirfd, path, flags|syscall.O_DIRECTORY, mode)
		if err == nil {
			return fd, nil
		}
		if err != syscall.ENOTDIR {
			return fd, err
		}
	}
	return syscall.Openat(dirfd, path, flags, mode)
}

// Unlinkat is unlinkat(2). The exported syscall wrapper restarts the
// name service RPC on EINTR.
func Unlinkat(dirfd int, path string, flags int) error {
	return syscall.Unlinkat(dirfd, path, flags)
}

// Fstatat is fstatat(2). The exported syscall wrapper restarts the
// name service RPC on EINTR.
func Fstatat(dirfd int, path string, st *syscall.Stat_t, flags int) error {
	return syscall.Fstatat(dirfd, path, st, flags)
}
