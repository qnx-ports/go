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

//go:nosplit
//go:cgo_unsafe_args
func posix_madvise(v unsafe.Pointer, n uintptr, flags int32) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(posix_madvise_trampoline)), unsafe.Pointer(&v))
	KeepAlive(v)
	KeepAlive(n)
	KeepAlive(flags)
	return ret
}
func posix_madvise_trampoline()

func madvise(addr unsafe.Pointer, n uintptr, flags int32) int32 {
	return posix_madvise(addr, n, flags)
}

//go:nosplit
//go:cgo_unsafe_args
func poll(pfds *pollfd, npfds uintptr, timeout uintptr) (int32, int32) {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(poll_trampoline)), unsafe.Pointer(&pfds))
	KeepAlive(pfds)
	KeepAlive(npfds)
	KeepAlive(timeout)
	if ret < 0 {
		return -1, -ret
	} else {
		return ret, 0
	}
}
func poll_trampoline()

//go:nosplit
func setNonblock(fd int32) {
	flags, _ := fcntl(fd, _F_GETFL, 0)
	if flags != -1 {
		fcntl(fd, _F_SETFL, flags|_O_NONBLOCK)
	}
}

//go:nosplit
//go:cgo_unsafe_args
func sigprocmask(how uint32, new *sigset, old *sigset) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(sigprocmask_trampoline)), unsafe.Pointer(&how))
	KeepAlive(new)
	KeepAlive(old)
	return ret
}
func sigprocmask_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func setitimer(mode int32, new, old *itimerval) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(setitimer_trampoline)), unsafe.Pointer(&mode))
	KeepAlive(new)
	KeepAlive(old)
}
func setitimer_trampoline()

// Per-thread CPU profiling timers (see setThreadCPUProfiler in os_qnx.go).
// Return 0 on success or -errno, matching the Linux runtime's usage.

//go:nosplit
//go:cgo_unsafe_args
func timer_create(clockid int32, sevp *sigevent, timerid *int32) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(timer_create_trampoline)), unsafe.Pointer(&clockid))
	KeepAlive(sevp)
	KeepAlive(timerid)
	return ret
}
func timer_create_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func timer_settime(timerid int32, flags int32, new, old *itimerspec) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(timer_settime_trampoline)), unsafe.Pointer(&timerid))
	KeepAlive(flags)
	KeepAlive(new)
	KeepAlive(old)
	return ret
}
func timer_settime_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func timer_delete(timerid int32) int32 {
	return libcCall(unsafe.Pointer(abi.FuncPCABI0(timer_delete_trampoline)), unsafe.Pointer(&timerid))
}
func timer_delete_trampoline()

//go:nosplit
func osyield() {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(sched_yield_trampoline)), unsafe.Pointer(nil))
}
func sched_yield_trampoline()

//go:nosplit
func osyield_no_g() {
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(sched_yield_trampoline)), unsafe.Pointer(nil))
}

func issetugid() (ret int32) {
	return 0
}

//go:linkname syscall_syscall syscall.syscall
//go:nosplit
//go:cgo_unsafe_args
func syscall_syscall(fn, a1, a2, a3 uintptr) (r1, r2, err uintptr) {
	entersyscall()
	libcCall(unsafe.Pointer(abi.FuncPCABI0(syscall)), unsafe.Pointer(&fn))
	exitsyscall()
	return
}
func syscall()

//go:linkname syscall_syscall6 syscall.syscall6
//go:nosplit
//go:cgo_unsafe_args
func syscall_syscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, err uintptr) {
	entersyscall()
	libcCall(unsafe.Pointer(abi.FuncPCABI0(syscall6)), unsafe.Pointer(&fn))
	exitsyscall()
	return
}
func syscall6()

//go:linkname syscall_syscall6X syscall.syscall6X
//go:nosplit
//go:cgo_unsafe_args
func syscall_syscall6X(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, err uintptr) {
	entersyscall()
	libcCall(unsafe.Pointer(abi.FuncPCABI0(syscall6X)), unsafe.Pointer(&fn))
	exitsyscall()
	return
}
func syscall6X()

//go:linkname syscall_syscallX syscall.syscallX
//go:nosplit
//go:cgo_unsafe_args
func syscall_syscallX(fn, a1, a2, a3 uintptr) (r1, r2, err uintptr) {
	entersyscall()
	libcCall(unsafe.Pointer(abi.FuncPCABI0(syscallX)), unsafe.Pointer(&fn))
	exitsyscall()
	return
}
func syscallX()

//go:linkname syscall_rawSyscall syscall.rawSyscall
//go:nosplit
//go:cgo_unsafe_args
func syscall_rawSyscall(fn, a1, a2, a3 uintptr) (r1, r2, err uintptr) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(syscall)), unsafe.Pointer(&fn))
	return
}

//go:linkname syscall_rawSyscall6 syscall.rawSyscall6
//go:nosplit
//go:cgo_unsafe_args
func syscall_rawSyscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, err uintptr) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(syscall6)), unsafe.Pointer(&fn))
	return
}

//go:linkname syscall_rawSyscall6X syscall.rawSyscall6X
//go:nosplit
//go:cgo_unsafe_args
func syscall_rawSyscall6X(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, err uintptr) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(syscall6X)), unsafe.Pointer(&fn))
	return
}

//go:linkname syscall_rawSyscallX syscall.rawSyscallX
//go:nosplit
//go:cgo_unsafe_args
func syscall_rawSyscallX(fn, a1, a2, a3 uintptr) (r1, r2, err uintptr) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(syscallX)), unsafe.Pointer(&fn))
	return
}
