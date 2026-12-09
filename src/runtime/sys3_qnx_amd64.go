/*
 * $QNXLicenseC:
 * Copyright 2025, QNX Software Systems. All Rights Reserved.
 *
 * You must obtain a written license from and pay applicable license fees to QNX
 * Software Systems before you may reproduce, modify or distribute this software,
 * or any work that includes all or part of this software.   Free development
 * licenses are available for evaluation and non-commercial purposes.  For more
 * information visit http://licensing.qnx.com or email licensing@qnx.com.
 *
 * This file may contain contributions from others.  Please review this entire
 * file for other proprietary rights or license notices, as well as the QNX
 * Development Suite License Guide at http://licensing.qnx.com/license-guide/
 * for other information.
 * $
 */

package runtime

import (
	"internal/abi"
	"unsafe"
)

// Time. (_CLOCK_* come from defs1_qnx_amd64.go.)

//go:nosplit
func nanotime1() int64 {
	var ts timespec
	args := struct {
		clock_id int32
		tp       unsafe.Pointer
	}{_CLOCK_MONOTONIC, unsafe.Pointer(&ts)}
	if errno := libcCall(unsafe.Pointer(abi.FuncPCABI0(clock_gettime_trampoline)), unsafe.Pointer(&args)); errno < 0 {
		// Avoid growing the nosplit stack.
		systemstack(func() {
			println("runtime: errno", -errno)
			throw("clock_gettime failed")
		})
	}
	return ts.Sec*1e9 + ts.Nsec
}
func clock_gettime_trampoline()

//go:nosplit
func walltime() (int64, int32) {
	var ts timespec
	args := struct {
		clock_id int32
		tp       unsafe.Pointer
	}{_CLOCK_REALTIME, unsafe.Pointer(&ts)}
	if errno := libcCall(unsafe.Pointer(abi.FuncPCABI0(clock_gettime_trampoline)), unsafe.Pointer(&args)); errno < 0 {
		// Avoid growing the nosplit stack.
		systemstack(func() {
			println("runtime: errno", -errno)
			throw("clock_gettime failed")
		})
	}
	return ts.Sec, int32(ts.Nsec)
}

// Memory.

// mmap is used to do low-level memory allocation via mmap. Don't allow stack
// splits, since this function (used by sysAlloc) is called in a lot of low-level
// parts of the runtime and callers often assume it won't acquire any locks.
//
//go:nosplit
func mmap(addr unsafe.Pointer, n uintptr, prot, flags, fd int32, off uint32) (unsafe.Pointer, int) {
	args := struct {
		addr            unsafe.Pointer
		n               uintptr
		prot, flags, fd int32
		off             uint32
		ret1            unsafe.Pointer
		ret2            int
	}{addr, n, prot, flags, fd, off, nil, 0}
	libcCall(unsafe.Pointer(abi.FuncPCABI0(mmap_trampoline)), unsafe.Pointer(&args))
	KeepAlive(addr) // Just for consistency. Hopefully addr is not a Go address.
	return args.ret1, args.ret2
}
func mmap_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func munmap(addr unsafe.Pointer, n uintptr) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(munmap_trampoline)), unsafe.Pointer(&addr))
	KeepAlive(addr) // Just for consistency. Hopefully addr is not a Go address.
}
func munmap_trampoline()

// POSIX semaphores, used for parking Ms (lock_sema.go).

// semt mirrors QNX's sem_t (struct _sync_sem from <sys/target_nto.h>):
// a 4-byte count/fd union followed by a 4-byte owner field.
type semt struct {
	val [2]uint32
}

// Compile-time size assertions: struct _sync_sem is exactly 8 bytes on
// this ABI (verified against <sys/target_nto.h> and on-device). If the
// mirror ever drifts from 8, one of these two declarations fails to
// compile (negative array length).
var _ [int(unsafe.Sizeof(semt{})) - 8]struct{}
var _ [8 - int(unsafe.Sizeof(semt{}))]struct{}

//go:nosplit
//go:cgo_unsafe_args
func sem_init(sem *semt, pshared, value int32) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(sem_init_trampoline)), unsafe.Pointer(&sem))
	KeepAlive(sem)
	return ret
}
func sem_init_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func sem_wait(sem *semt) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(sem_wait_trampoline)), unsafe.Pointer(&sem))
	KeepAlive(sem)
	return ret
}
func sem_wait_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func sem_post(sem *semt) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(sem_post_trampoline)), unsafe.Pointer(&sem))
	KeepAlive(sem)
	return ret
}
func sem_post_trampoline()

// sem_timedwait takes an absolute CLOCK_REALTIME deadline.
//
//go:nosplit
//go:cgo_unsafe_args
func sem_timedwait(sem *semt, ts *timespec) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(sem_timedwait_trampoline)), unsafe.Pointer(&sem))
	KeepAlive(sem)
	KeepAlive(ts)
	return ret
}
func sem_timedwait_trampoline()
