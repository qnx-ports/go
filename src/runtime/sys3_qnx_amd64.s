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
	MOVQ	8(DI), SI		// arg 2 tp
	MOVL	0(DI), DI		// arg 1 clock_id
	CALL	libc_clock_gettime(SB)
	TESTL	AX, AX
	JEQ	noerr
	CALL	libc_errno(SB)
	MOVL	(AX), AX
	NEGL	AX			// caller expects negative errno value
noerr:
	RET

TEXT runtime·mmap_trampoline(SB),NOSPLIT,$0
	MOVQ	DI, BX
	MOVQ	0(BX), DI		// arg 1 addr
	MOVQ	8(BX), SI		// arg 2 len
	MOVL	16(BX), DX		// arg 3 prot
	MOVL	20(BX), CX		// arg 4 flags
	MOVL	24(BX), R8		// arg 5 fid
	MOVL	28(BX), R9		// arg 6 offset
	CALL	libc_mmap(SB)
	XORL	DX, DX
	CMPQ	AX, $-1
	JNE	ok
	CALL	libc_errno(SB)
	MOVLQSX	(AX), DX		// errno
	XORQ	AX, AX
ok:
	MOVQ	AX, 32(BX)
	MOVQ	DX, 40(BX)
	RET

TEXT runtime·munmap_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 len
	MOVQ	0(DI), DI		// arg 1 addr
	CALL	libc_munmap(SB)
	TESTQ	AX, AX
	JEQ	2(PC)
	MOVL	$0xf1, 0xf1		// crash
	RET

TEXT runtime·sem_init_trampoline(SB),NOSPLIT,$0
	MOVL	8(DI), SI		// arg 2 pshared
	MOVL	12(DI), DX		// arg 3 value
	MOVQ	0(DI), DI		// arg 1 sem
	CALL	libc_sem_init(SB)
	CMPL	AX, $-1
	JNE	ok
	CALL	libc_errno(SB)
	MOVL	(AX), AX
	NEGL	AX
ok:
	RET

TEXT runtime·sem_wait_trampoline(SB),NOSPLIT,$0
	MOVQ	0(DI), DI		// arg 1 sem
	CALL	libc_sem_wait(SB)
	CMPL	AX, $-1
	JNE	ok
	CALL	libc_errno(SB)
	MOVL	(AX), AX
	NEGL	AX
ok:
	RET

TEXT runtime·sem_post_trampoline(SB),NOSPLIT,$0
	MOVQ	0(DI), DI		// arg 1 sem
	CALL	libc_sem_post(SB)
	CMPL	AX, $-1
	JNE	ok
	CALL	libc_errno(SB)
	MOVL	(AX), AX
	NEGL	AX
ok:
	RET

TEXT runtime·sem_timedwait_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 ts
	MOVQ	0(DI), DI		// arg 1 sem
	CALL	libc_sem_timedwait(SB)
	CMPL	AX, $-1
	JNE	ok
	CALL	libc_errno(SB)
	MOVL	(AX), AX
	NEGL	AX
ok:
	RET

// func sysconf(name int32) int64
TEXT runtime·sysconf(SB),NOSPLIT|NOFRAME,$0
	MOVL	name+0(FP), DI
	MOVQ	SP, BX			// BX is preserved by C
	ANDQ	$~15, SP		// alignment for x86_64 ABI
	CALL	libc_sysconf(SB)
	MOVQ	BX, SP
	MOVQ	AX, ret+8(FP)
	RET

// func sigfwd(fn uintptr, sig uint32, info *siginfo, ctx unsafe.Pointer)
TEXT runtime·sigfwd(SB),NOSPLIT,$0-32
	MOVQ	fn+0(FP),    AX
	MOVL	sig+8(FP),   DI
	MOVQ	info+16(FP), SI
	MOVQ	ctx+24(FP),  DX
	MOVQ	SP, BX		// callee-saved
	ANDQ	$~15, SP	// alignment for x86_64 ABI
	CALL	AX
	MOVQ	BX, SP
	RET

TEXT runtime·settls(SB),NOSPLIT,$0
	// Nothing to do: the thread's TLS is already set up
	// (by pthread_create/mstart_stub for spawned threads,
	// by the QNX startup code for the initial thread).
	RET
