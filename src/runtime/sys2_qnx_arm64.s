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

// fcntl_trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·fcntl_trampoline(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args
	MOVW	0(R19), R0		// arg 1 - fd
	MOVW	4(R19), R1		// arg 2 - cmd
	MOVW	8(R19), R2		// arg 3 - arg
	MOVD	$0, R3			// vararg
	CALL	libc_fcntl(SB)
	MOVD	$0, R1
	CMPW	$-1, R0		// fcntl returns int; w0's upper half is undefined,
	BNE	fcntl_noerr		// so compare 32 bits (a 64-bit CMP misses the error)
	CALL	libc_errno(SB)
	MOVW	(R0), R1
	MOVW	$-1, R0
fcntl_noerr:
	MOVW	R0, 12(R19)
	MOVW	R1, 16(R19)
	RET

// pipe2_trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·pipe2_trampoline(SB),NOSPLIT,$0
	MOVW	8(R0), R1		// arg 2 flags
	MOVD	0(R0), R0		// arg 1 filedes
	CALL	libc_pipe2(SB)
	CMPW	$0, R0
	BNE	pipe2_noerr
	RET
pipe2_noerr:
	CALL	libc_errno(SB)
	MOVW	(R0), R0		// errno
	NEG	R0, R0			// caller expects negative errno value
	RET

// sched_yield_trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·sched_yield_trampoline(SB),NOSPLIT,$0
	CALL	libc_sched_yield(SB)
	RET

// pthread_attr_* trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·pthread_attr_init_trampoline(SB),NOSPLIT,$0
	MOVD	0(R0), R0		// arg 1 - attr
	CALL	libc_pthread_attr_init(SB)
	RET

TEXT runtime·pthread_attr_getstacksize_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - stacksize
	MOVD	0(R0), R0		// arg 1 - attr
	CALL	libc_pthread_attr_getstacksize(SB)
	RET

TEXT runtime·pthread_attr_setdetachstate_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - detachstate
	MOVD	0(R0), R0		// arg 1 - attr
	CALL	libc_pthread_attr_setdetachstate(SB)
	RET

TEXT runtime·pthread_attr_destroy_trampoline(SB),NOSPLIT,$0
	MOVD	0(R0), R0		// arg 1 - attr
	CALL	libc_pthread_attr_destroy(SB)
	RET

// pthread_create_trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·pthread_create_trampoline(SB),NOSPLIT,$16
	MOVD	0(R0), R1		// arg 2 - attr
	MOVD	8(R0), R2		// arg 3 - start
	MOVD	16(R0), R3		// arg 4 - arg
	SUB	$16, RSP
	MOVD	RSP, R0			// arg 1 - &threadid (discard)
	CALL	libc_pthread_create(SB)
	ADD	$16, RSP
	RET

// sigtramp modeled on sys_openbsd_arm64.s
TEXT runtime·sigtramp(SB),NOSPLIT|TOPFRAME,$192
	// Save callee-save registers in the case of signal forwarding.
	// Please refer to https://golang.org/issue/31827 .
	SAVE_R19_TO_R28(8*4)
	SAVE_F8_TO_F15(8*14)

	// If called from an external code context, g will not be set.
	// Save R0, since runtime·load_g will clobber it.
	MOVW	R0, 8(RSP)		// signum
	BL	runtime·load_g(SB)

	// Restore signum to R0.
	MOVW	8(RSP), R0
	// R1 and R2 already contain info and ctx, respectively.
	BL	runtime·sigtrampgo<ABIInternal>(SB)

	// Restore callee-save registers.
	RESTORE_R19_TO_R28(8*4)
	RESTORE_F8_TO_F15(8*14)

	RET

// sigaction_trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·sigaction_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 new
	MOVD	16(R0), R2		// arg 3 old
	MOVW	0(R0), R0		// arg 1 sig
	CALL	libc_sigaction(SB)
	CMPW	$0, R0
	BEQ	sa_ok			// success: skip crash
	MOVD	$0, R0			// crash on syscall failure
	MOVD	R0, (R0)
sa_ok:
	RET

// sigaltstack_trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·sigaltstack_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 old
	MOVD	0(R0), R0		// arg 1 new
	CALL	libc_sigaltstack(SB)
	CMP	$0, R0
	BEQ	sas_ok			// success: skip crash
	MOVD	$0, R0			// crash on syscall failure
	MOVD	R0, (R0)
sas_ok:
	RET

// thrkill_trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·thrkill_trampoline(SB),NOSPLIT,$0
	MOVW	8(R0), R1		// arg 2 - signal
	MOVD	$0, R2			// arg 3 - tcb
	MOVW	0(R0), R0		// arg 1 - tid
	CALL	libc_thrkill(SB)
	RET

// getthrid_trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·getthrid_trampoline(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args
	CALL	libc_getthrid(SB)
	MOVW	R0, 0(R19)		// return value
	RET

// raiseproc_trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·raiseproc_trampoline(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args
	CALL	libc_getpid(SB)		// arg 1 - pid
	MOVW	0(R19), R1		// arg 2 - signal
	CALL	libc_kill(SB)
	RET

// mstart_stub modeled on sys_openbsd_arm64.s
TEXT runtime·mstart_stub(SB),NOSPLIT,$144
	// R0 points to the m.
	// We are already on m's g0 stack.

	// Save callee-save registers.
	SAVE_R19_TO_R28(8)
	SAVE_F8_TO_F15(88)

	MOVD	m_g0(R0), g
	BL	runtime·save_g(SB)

	BL	runtime·mstart(SB)

	// Restore callee-save registers.
	RESTORE_R19_TO_R28(8)
	RESTORE_F8_TO_F15(88)

	// Go is all done with this OS thread.
	// Tell pthread everything is ok (we never join with this thread, so
	// the value here doesn't really matter).
	MOVD	$0, R0

	RET

// usleep_trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·usleep_trampoline(SB),NOSPLIT,$0
	MOVW	0(R0), R0		// arg 1 usec
	CALL	libc_usleep(SB)
	RET

// open_trampoline modeled on sys_openbsd_arm64.s
TEXT runtime·open_trampoline(SB),NOSPLIT,$0
	MOVW	8(R0), R1		// arg 2 - flags
	MOVW	12(R0), R2		// arg 3 - mode
	MOVD	0(R0), R0		// arg 1 - path
	MOVD	$0, R3			// varargs
	CALL	libc_open(SB)
	RET
