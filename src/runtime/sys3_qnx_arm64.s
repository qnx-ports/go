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
#include "textflag.h"

// errno handling: libc functions return -1 on failure and set errno;
// libc_errno (mapped to __get_errno_ptr) returns a pointer to errno.

TEXT runtime·clock_gettime_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 tp
	MOVW	0(R0), R0		// arg 1 clock_id
	CALL	libc_clock_gettime(SB)
	CMPW	$0, R0
	BEQ	clock_noerr
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0			// caller expects negative errno value
clock_noerr:
	RET

TEXT runtime·mmap_trampoline(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args
	MOVD	0(R19), R0		// arg 1 addr
	MOVD	8(R19), R1		// arg 2 len
	MOVW	16(R19), R2		// arg 3 prot
	MOVW	20(R19), R3		// arg 4 flags
	MOVW	24(R19), R4		// arg 5 fid
	MOVW	28(R19), R5		// arg 6 offset
	CALL	libc_mmap(SB)
	MOVD	$0, R1
	CMP	$-1, R0
	BNE	mmap_ok
	CALL	libc_errno(SB)
	MOVW	(R0), R1		// errno
	MOVD	$0, R0
mmap_ok:
	MOVD	R0, 32(R19)
	MOVD	R1, 40(R19)
	RET

TEXT runtime·munmap_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 len
	MOVD	0(R0), R0		// arg 1 addr
	CALL	libc_munmap(SB)
	CMP	$0, R0
	BEQ	munmap_ok		// success: munmap returned 0
	MOVD	$0, R0
	MOVD	R0, (R0)		// crash on failure (matches amd64 port)
munmap_ok:
	RET

TEXT runtime·sem_init_trampoline(SB),NOSPLIT,$0
	MOVW	8(R0), R1		// arg 2 pshared
	MOVW	12(R0), R2		// arg 3 value
	MOVD	0(R0), R0		// arg 1 sem
	CALL	libc_sem_init(SB)
	CMPW	$-1, R0
	BNE	seminit_ok
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0
seminit_ok:
	RET

TEXT runtime·sem_wait_trampoline(SB),NOSPLIT,$0
	MOVD	0(R0), R0		// arg 1 sem
	CALL	libc_sem_wait(SB)
	CMPW	$-1, R0
	BNE	semwait_ok
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0
semwait_ok:
	RET

TEXT runtime·sem_post_trampoline(SB),NOSPLIT,$0
	MOVD	0(R0), R0		// arg 1 sem
	CALL	libc_sem_post(SB)
	CMPW	$-1, R0
	BNE	sempost_ok
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0
sempost_ok:
	RET

TEXT runtime·sem_timedwait_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 ts
	MOVD	0(R0), R0		// arg 1 sem
	CALL	libc_sem_timedwait(SB)
	CMPW	$-1, R0
	BNE	semtd_ok
	CALL	libc_errno(SB)
	MOVW	(R0), R0
	NEG	R0, R0
semtd_ok:
	RET

// func sysconf(name int32) int64
// Direct Go->libc call (not a libcCall trampoline): must preserve the
// caller's link register across the call, or the trailing RET would return
// into this function (infinite loop) on arm64.
TEXT runtime·sysconf(SB),NOSPLIT,$16
	MOVW	name+0(FP), R0		// arg (C ABI: name in R0)
	MOVD	LR, 8(RSP)			// save caller's return address
	BL	libc_sysconf(SB)
	MOVD	8(RSP), LR			// restore
	MOVD	R0, ret+8(FP)
	RET

// func sigfwd(fn uintptr, sig uint32, info *siginfo, ctx unsafe.Pointer)
TEXT runtime·sigfwd(SB),NOSPLIT,$0-32
	MOVW	sig+8(FP), R0
	MOVD	info+16(FP), R1
	MOVD	ctx+24(FP), R2
	MOVD	fn+0(FP), R11
	BL	(R11)
	RET

TEXT runtime·settls(SB),NOSPLIT,$0
	// Nothing to do: the thread's TLS is already set up
	// (by pthread_create/mstart_stub for spawned threads,
	// by the QNX startup code for the initial thread).
	RET
