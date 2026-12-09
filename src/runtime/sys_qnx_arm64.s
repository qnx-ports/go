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

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_arm64.h"

TEXT runtime·posix_madvise_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1	// arg 2 length
	MOVD	16(R0), R2	// arg 3 flags
	MOVD	0(R0), R0	// arg 1 address
	CALL	libc_posix_madvise(SB)
	RET

TEXT runtime·poll_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1	// arg 2 npfds
	MOVW	16(R0), R2	// arg 3 timeout
	MOVD	0(R0), R0	// arg 1 pollfd
	CALL	libc_poll(SB)
	CMPW	$-1, R0
	BNE	poll_noerr
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0
poll_noerr:
	RET

TEXT runtime·sigprocmask_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1	// arg 2 set
	MOVD	16(R0), R2	// arg 3 oset
	MOVW	0(R0), R0	// arg 1 how
	CALL	libc_sigprocmask(SB)
	CMPW	$-1, R0
	BNE	sigprocmask_noerr
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0
sigprocmask_noerr:
	RET

TEXT runtime·setitimer_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1	// arg 2 value
	MOVD	16(R0), R2	// arg 3 ovalue
	MOVW	0(R0), R0	// arg 1 which
	CALL	libc_setitimer(SB)
	CMPW	$-1, R0
	BNE	setitimer_noerr
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0
setitimer_noerr:
	RET

// Per-thread CPU profiling timers; error convention as above (-errno or 0).
TEXT runtime·timer_create_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1	// arg 2 sevp
	MOVD	16(R0), R2	// arg 3 timerid
	MOVW	0(R0), R0	// arg 1 clockid
	CALL	libc_timer_create(SB)
	CMPW	$-1, R0
	BNE	timer_create_noerr
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0
timer_create_noerr:
	RET

TEXT runtime·timer_settime_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R2		// arg 3 value
	MOVD	16(R0), R3	// arg 4 ovalue
	MOVW	4(R0), R1	// arg 2 flags
	MOVW	0(R0), R0	// arg 1 timerid
	CALL	libc_timer_settime(SB)
	CMPW	$-1, R0
	BNE	timer_settime_noerr
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0
timer_settime_noerr:
	RET

TEXT runtime·timer_delete_trampoline(SB),NOSPLIT,$0
	MOVW	0(R0), R0	// arg 1 timerid
	CALL	libc_timer_delete(SB)
	CMPW	$-1, R0
	BNE	timer_delete_noerr
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0
timer_delete_noerr:
	RET

// func closefd(fd int32) int32
// Direct Go->libc calls (not libcCall trampolines): on arm64 the caller's
// link register must be preserved across the BL to libc or the trailing RET
// would jump back into this function.
// Like darwin, closefd returns libc's raw value (-1 on error, not -errno);
// TestBadOpen pins this semantics and all in-runtime callers ignore the result.
TEXT runtime·closefd(SB),NOSPLIT,$16-12
	MOVW	fd+0(FP), R0
	MOVD	LR, 8(RSP)
	BL	libc_closefd(SB)
	MOVD	8(RSP), LR
	MOVW	R0, ret+8(FP)
	RET

// func read(fd int32, p unsafe.Pointer, n int32) int32
TEXT runtime·read(SB),NOSPLIT,$16-28
	MOVW	fd+0(FP), R0
	MOVD	p+8(FP), R1
	MOVW	n+16(FP), R2
	MOVD	LR, 8(RSP)
	BL	libc_read(SB)
	CMPW	$-1, R0
	BNE	read_noerr
	BL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0
read_noerr:
	MOVD	8(RSP), LR
	MOVW	R0, ret+24(FP)
	RET

// func write1(fd uintptr, p unsafe.Pointer, n int32) int32
TEXT runtime·write1(SB),NOSPLIT,$16-28
	MOVD	fd+0(FP), R0
	MOVD	p+8(FP), R1
	MOVW	n+16(FP), R2
	MOVD	LR, 8(RSP)
	BL	libc_write(SB)
	CMPW	$-1, R0
	BNE	write1_noerr
	BL	libc_errno(SB)
	MOVW	(0)(R0), R0
	NEG	R0, R0
write1_noerr:
	MOVD	8(RSP), LR
	MOVW	R0, ret+24(FP)
	RET

// func exitThread(wait *atomic.Uint32)
TEXT runtime·exitThread(SB),NOSPLIT,$16-8
	MOVD	wait+0(FP), R0
	// We're done using the stack.
	MOVW	$0, R1
	STLRW	R1, (R0)
	MOVW	$0, R0	// pthread_exit(NULL value_ptr)
	MOVD	LR, 8(RSP)
	BL	libc_pthread_exit(SB)
	MOVD	8(RSP), LR
	RET

// func exit(code int32)
TEXT runtime·exit(SB),NOSPLIT,$16-4
	MOVW	code+0(FP), R0
	MOVD	LR, 8(RSP)
	BL	libc_exit(SB)
	MOVD	8(RSP), LR
	RET

// syscall calls a function in libc on behalf of the syscall package.
// syscall takes a pointer to a struct like:
// struct {
//	fn    uintptr
//	a1    uintptr
//	a2    uintptr
//	a3    uintptr
//	r1    uintptr
//	r2    uintptr
//	err   uintptr
// }
// syscall must be called on the g0 stack with the
// C calling convention (use libcCall).
//
// syscall expects a 32-bit result and tests for 32-bit -1
// to decide there was an error.
TEXT runtime·syscall(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args

	MOVD	(0*8)(R19), R11		// fn
	MOVD	(1*8)(R19), R0		// a1
	MOVD	(2*8)(R19), R1		// a2
	MOVD	(3*8)(R19), R2		// a3
	MOVD	$0, R3			// vararg

	CALL	R11

	MOVD	R0, (4*8)(R19)		// r1
	MOVD	R1, (5*8)(R19)		// r2
	MOVD	$0, (6*8)(R19)		// err

	// Standard libc functions return -1 on error
	// and set errno.
	CMPW	$-1, R0
	BNE	syscall_noerr

	// Get error code from libc.
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	MOVD	R0, (6*8)(R19)		// err

syscall_noerr:
	RET

// syscall6 calls a function in libc on behalf of the syscall package.
// syscall6 takes a pointer to a struct like:
// struct {
//	fn    uintptr
//	a1    uintptr
//	a2    uintptr
//	a3    uintptr
//	a4    uintptr
//	a5    uintptr
//	a6    uintptr
//	r1    uintptr
//	r2    uintptr
//	err   uintptr
// }
// syscall6 must be called on the g0 stack with the
// C calling convention (use libcCall).
//
// syscall6 expects a 32-bit result and tests for 32-bit -1
// to decide there was an error.
TEXT runtime·syscall6(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args

	MOVD	(0*8)(R19), R11		// fn
	MOVD	(1*8)(R19), R0		// a1
	MOVD	(2*8)(R19), R1		// a2
	MOVD	(3*8)(R19), R2		// a3
	MOVD	(4*8)(R19), R3		// a4
	MOVD	(5*8)(R19), R4		// a5
	MOVD	(6*8)(R19), R5		// a6
	MOVD	$0, R6			// vararg

	CALL	R11

	MOVD	R0, (7*8)(R19)		// r1
	MOVD	R1, (8*8)(R19)		// r2
	MOVD	$0, (9*8)(R19)		// err

	CMPW	$-1, R0
	BNE	syscall6_noerr

	CALL	libc_errno(SB)
	MOVW	(R0), R0
	MOVD	R0, (9*8)(R19)		// err

syscall6_noerr:
	RET

// syscall6X is like syscall6 but expects a 64-bit result
// and tests for 64-bit -1 to decide there was an error.
TEXT runtime·syscall6X(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args

	MOVD	(0*8)(R19), R11		// fn
	MOVD	(1*8)(R19), R0		// a1
	MOVD	(2*8)(R19), R1		// a2
	MOVD	(3*8)(R19), R2		// a3
	MOVD	(4*8)(R19), R3		// a4
	MOVD	(5*8)(R19), R4		// a5
	MOVD	(6*8)(R19), R5		// a6
	MOVD	$0, R6			// vararg

	CALL	R11

	MOVD	R0, (7*8)(R19)		// r1
	MOVD	R1, (8*8)(R19)		// r2

	CMP	$-1, R0
	BNE	syscall6X_noerr

	CALL	libc_errno(SB)
	MOVW	(R0), R0
	MOVD	R0, (9*8)(R19)		// err

syscall6X_noerr:
	RET

// syscallX is like syscall but expects a 64-bit result
// and tests for 64-bit -1 to decide there was an error.
TEXT runtime·syscallX(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args

	MOVD	(0*8)(R19), R11		// fn
	MOVD	(1*8)(R19), R0		// a1
	MOVD	(2*8)(R19), R1		// a2
	MOVD	(3*8)(R19), R2		// a3
	MOVD	$0, R3			// vararg

	CALL	R11

	MOVD	R0, (4*8)(R19)		// r1
	MOVD	R1, (5*8)(R19)		// r2

	// Standard libc functions return -1 on error
	// and set errno.
	CMP	$-1, R0
	BNE	syscallX_noerr

	// Get error code from libc.
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	MOVD	R0, (6*8)(R19)		// err

syscallX_noerr:
	RET
