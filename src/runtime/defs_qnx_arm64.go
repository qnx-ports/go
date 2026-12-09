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

//go:build ignore

/*
Input to cgo -cdefs. Architecture-specific half for arm64; generate together
with the shared defs_qnx.go input (see the merge command in defs_qnx.go):

GOOS=qnx GOARCH=arm64 CC=cc go tool cgo -godefs defs_qnx.go > /tmp/defs1.go && \
go tool cgo -godefs defs_qnx_arm64.go | tail -n +6 >> /tmp/defs1.go && mv /tmp/defs1.go defs1_qnx_arm64.go
*/

// +godefs map struct_aarch64_fpu_registers [528]byte

package runtime

/*
#include <signal.h>
#include <ucontext.h>
*/
import "C"

type reg C.AARCH64_CPU_REGISTERS
type mcontext C.mcontext_t

type ucontext struct {
	uc_link    *ucontext
	uc_sigmask sigset
	uc_stack   stackt
	// QNX's AARCH64_CPU_REGISTERS (the first member of mcontext_t) is
	// declared __attribute__((__aligned__(16))). That makes mcontext_t a
	// 16-byte-aligned type, so the C compiler inserts 8 bytes of padding
	// after the 24-byte uc_stack (which ends at offset 40) to bring
	// uc_mcontext up to offset 48. cgo -godefs does not preserve C
	// alignment padding, so the generated field must carry an explicit
	// pad here: reading the register set through the wrong offset shifts
	// every field by one uint64 (ctxt.sp() returns garbage, breaking
	// async preemption, and sigreturn clobbers the wrong slots).
	_           uint64
	uc_mcontext mcontext
}
