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
#include "cgo/abi_amd64.h"

TEXT runtime·posix_madvise_trampoline(SB),NOSPLIT,$0
    MOVQ    8(DI), SI   // arg 2 length
    MOVQ    16(DI), DX  // arg 3 flags
    MOVQ    0(DI), DI   // arg 1 address
    CALL    libc_posix_madvise(SB)
    RET

TEXT runtime·poll_trampoline(SB),NOSPLIT,$0
    MOVQ    8(DI), SI   // arg 2 npfds
    MOVQ    16(DI), DX  // arg 3 timeout
    MOVQ    0(DI), DI   // arg 1 pollfd
    CALL    libc_poll(SB)
    CMPL    AX, $-1
    JNE     poll_noerr
    CALL    libc_errno(SB)
    MOVL    (AX), AX
    NEGL    AX
poll_noerr:
    RET

TEXT runtime·sigprocmask_trampoline(SB),NOSPLIT,$0
    MOVQ    8(DI), SI   // arg2 set
    MOVQ    16(DI), DX  // arg3 oset
    MOVQ    0(DI), DI   // arg1 how
    CALL    libc_sigprocmask(SB)
    CMPL    AX, $-1
    JNE     sigprocmask_noerr
    CALL    libc_errno(SB)
    MOVL    (AX), AX
    NEGL    AX
sigprocmask_noerr:
    RET

TEXT runtime·setitimer_trampoline(SB),NOSPLIT,$0
    MOVQ    8(DI), SI   // arg2 value
    MOVQ    16(DI), DX  // arg3 ovalue
    MOVQ    0(DI), DI   // arg1 which
    CALL	libc_setitimer(SB)
    CMPL	AX, $-1
    JNE	setitimer_noerr
    CALL	libc_errno(SB)
    MOVL	(AX), AX
    NEGL	AX
setitimer_noerr:
    RET

// Per-thread CPU profiling timers; error convention as above (-errno or 0).
TEXT runtime·timer_create_trampoline(SB),NOSPLIT,$0
    MOVQ	8(DI), SI	// arg 2 sevp
    MOVQ	16(DI), DX	// arg 3 timerid
    MOVL	0(DI), DI	// arg 1 clockid
    CALL	libc_timer_create(SB)
    CMPL	AX, $-1
    JNE	timer_create_noerr
    CALL	libc_errno(SB)
    MOVL	(AX), AX
    NEGL	AX
timer_create_noerr:
    RET

TEXT runtime·timer_settime_trampoline(SB),NOSPLIT,$0
    MOVQ	16(DI), CX	// arg 4 ovalue
    MOVQ	8(DI), DX	// arg 3 value
    MOVL	4(DI), SI	// arg 2 flags
    MOVL	0(DI), DI	// arg 1 timerid
    CALL	libc_timer_settime(SB)
    CMPL	AX, $-1
    JNE	timer_settime_noerr
    CALL	libc_errno(SB)
    MOVL	(AX), AX
    NEGL	AX
timer_settime_noerr:
    RET

TEXT runtime·timer_delete_trampoline(SB),NOSPLIT,$0
    MOVL	0(DI), DI	// arg 1 timerid
    CALL	libc_timer_delete(SB)
    CMPL	AX, $-1
    JNE	timer_delete_noerr
    CALL	libc_errno(SB)
    MOVL	(AX), AX
    NEGL	AX
timer_delete_noerr:
    RET

// func closefd(fd int32) int32
// Returns libc's raw value (-1 on error, not -errno); see sys_qnx_arm64.s.
TEXT runtime·closefd(SB),NOSPLIT|NOFRAME,$0-12
    MOVL    fd+0(FP), DI
    MOVQ    SP, BX          // BX is preserved by C
    ANDQ    $~15, SP        // alignment for x86_64 ABI
    CALL    libc_closefd(SB)
    MOVQ    BX, SP
    MOVL    AX, ret+8(FP)
    RET

// func read(fd int32, p unsafe.Pointer, n int32) int32
TEXT runtime·read(SB),NOSPLIT|NOFRAME,$0-28
    MOVL    fd+0(FP), DI
    MOVD    p+8(FP), SI
    MOVL    n+16(FP), DX
    MOVQ    SP, BX          // BX is preserved by C
    ANDQ    $~15, SP        // alignment for x86_64 ABI
    CALL    libc_read(SB)
    CMPL    AX, $-1
    JNE     read_noerr
    CALL    libc_errno(SB)
    MOVL    (AX), AX
    NEGL    AX
read_noerr:
    MOVQ    BX, SP
    MOVL    AX, ret+24(FP)
    RET
    
// func write1(fd uintptr, p unsafe.Pointer, n int32) int32
TEXT runtime·write1(SB),NOSPLIT|NOFRAME,$0-28
    MOVD    fd+0(FP), DI
    MOVD    p+8(FP), SI
    MOVL    n+16(FP), DX
    MOVQ    SP, BX          // BX is preserved by C
    ANDQ    $~15, SP        // alignment for x86_64 ABI
    CALL    libc_write(SB)
    CMPL    AX, $-1
    JNE     write1_noerr
    CALL    libc_errno(SB)
    MOVL    (AX), AX
    NEGL    AX
write1_noerr:
    MOVQ    BX, SP
    MOVL    AX, ret+24(FP)
    RET

// func exitThread(wait *atomic.Uint32)
TEXT runtime·exitThread(SB),NOSPLIT|NOFRAME,$0-8
    MOVD    wait+0(FP), DI
    // We're done using the stack.
    MOVL    $0, (DI)
    MOVQ    SP, BX          // BX is preserved by C
    XORL    DI, DI          // pthread_exit(NULL value_ptr)
    ANDQ    $~15, SP        // alignment for x86_64 ABI
    CALL    libc_pthread_exit(SB)
    MOVQ    BX, SP
    RET

// func exit(code int32)
TEXT runtime·exit(SB),NOSPLIT|NOFRAME,$0-4
    MOVL    code+0(FP), DI
    MOVQ    SP, BX          // BX is preserved by C
    ANDQ    $~15, SP        // alignment for x86_64 ABI
    CALL    libc_exit(SB)
    MOVQ    BX, SP
    RET

// syscall calls a function in libc on behalf of the syscall package.
// syscall takes a pointer to a struct like:
// struct {
//      fn    uintptr
//      a1    uintptr
//      a2    uintptr
//      a3    uintptr
//      r1    uintptr
//      r2    uintptr
//      err   uintptr
// }
// syscall must be called on the g0 stack with the
// C calling convention (use libcCall).
//
// syscall expects a 32-bit result and tests for 32-bit -1
// to decide there was an error.
TEXT	runtime·syscall(SB),NOSPLIT,$16
    MOVQ    (0*8)(DI), CX // fn
    MOVQ    (2*8)(DI), SI // a2
    MOVQ    (3*8)(DI), DX // a3
    MOVQ    DI, (SP)
    MOVQ    (1*8)(DI), DI // a1
    XORL    AX, AX        // vararg: say "no float args"
    CALL    CX
    MOVQ    (SP), DI
    MOVQ    AX, (4*8)(DI) // r1
    MOVQ    DX, (5*8)(DI) // r2
    MOVQ    $0, (6*8)(DI) // err
    CMPL    AX, $-1
    JNE syscall_noerr
    CALL    libc_errno(SB)
    MOVLQSX (AX), AX
    MOVQ    (SP), DI
    MOVQ    AX, (6*8)(DI) // err
syscall_noerr:
    XORL    AX, AX
    RET

// syscall6 calls a function in libc on behalf of the syscall package.
// syscall6 takes a pointer to a struct like:
// struct {
//      fn    uintptr
//      a1    uintptr
//      a2    uintptr
//      a3    uintptr
//      a4    uintptr
//      a5    uintptr
//      a6    uintptr
//      r1    uintptr
//      r2    uintptr
//      err   uintptr
// }
// syscall6 must be called on the g0 stack with the
// C calling convention (use libcCall).
//
// syscall6 expects a 32-bit result and tests for 32-bit -1
// to decide there was an error.
TEXT runtime·syscall6(SB),NOSPLIT,$16
    MOVQ	(0*8)(DI), R11// fn
    MOVQ	(2*8)(DI), SI // a2
    MOVQ	(3*8)(DI), DX // a3
    MOVQ	(4*8)(DI), CX // a4
    MOVQ	(5*8)(DI), R8 // a5
    MOVQ	(6*8)(DI), R9 // a6
    MOVQ	DI, (SP)
    MOVQ	(1*8)(DI), DI // a1
    XORL	AX, AX	      // vararg: say "no float args"
    CALL	R11
    MOVQ	(SP), DI
    MOVQ	AX, (7*8)(DI) // r1
    MOVQ	DX, (8*8)(DI) // r2
    MOVQ    $0, (9*8)(DI) // err
    CMPL	AX, $-1
    JNE	    syscall6_noerr
    CALL	libc_errno(SB)
    MOVLQSX	(AX), AX
    MOVQ	(SP), DI
    MOVQ	AX, (9*8)(DI) // err
syscall6_noerr:
    XORL	AX, AX
    RET

// syscall6X is like syscall6 but expects a 64-bit result
// and tests for 64-bit -1 to decide there was an error.
TEXT runtime·syscall6X(SB),NOSPLIT,$16
	MOVQ	(0*8)(DI), R11// fn
	MOVQ	(2*8)(DI), SI // a2
	MOVQ	(3*8)(DI), DX // a3
	MOVQ	(4*8)(DI), CX // a4
	MOVQ	(5*8)(DI), R8 // a5
	MOVQ	(6*8)(DI), R9 // a6
	MOVQ	DI, (SP)
	MOVQ	(1*8)(DI), DI // a1
	XORL	AX, AX	      // vararg: say "no float args"

	CALL	R11

	MOVQ	(SP), DI
	MOVQ	AX, (7*8)(DI) // r1
	MOVQ	DX, (8*8)(DI) // r2

	CMPQ	AX, $-1
	JNE	syscall6X_noerr

	CALL	libc_errno(SB)
	MOVLQSX	(AX), AX
	MOVQ	(SP), DI
	MOVQ	AX, (9*8)(DI) // err

syscall6X_noerr:
	XORL	AX, AX        // no error (it's ignored anyway)
	RET

// syscallX is like syscall but expects a 64-bit result
// and tests for 64-bit -1 to decide there was an error.
TEXT runtime·syscallX(SB),NOSPLIT,$16
	MOVQ	(0*8)(DI), CX // fn
	MOVQ	(2*8)(DI), SI // a2
	MOVQ	(3*8)(DI), DX // a3
	MOVQ	DI, (SP)
	MOVQ	(1*8)(DI), DI // a1
	XORL	AX, AX	      // vararg: say "no float args"

	CALL	CX

	MOVQ	(SP), DI
	MOVQ	AX, (4*8)(DI) // r1
	MOVQ	DX, (5*8)(DI) // r2

	// Standard libc functions return -1 on error
	// and set errno.
	CMPQ	AX, $-1
	JNE	syscallX_noerr

	// Get error code from libc.
	CALL	libc_errno(SB)
	MOVLQSX	(AX), AX
	MOVQ	(SP), DI
	MOVQ	AX, (6*8)(DI) // err

syscallX_noerr:
	XORL	AX, AX        // no error (it's ignored anyway)
	RET
