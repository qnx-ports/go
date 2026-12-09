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
Input to cgo -cdefs. Architecture-specific half for amd64; generate together
with the shared defs_qnx.go input (see the merge command in defs_qnx.go):

GOOS=qnx GOARCH=amd64 CC=cc go tool cgo -godefs defs_qnx.go > /tmp/defs1.go && \
go tool cgo -godefs defs_qnx_amd64.go | tail -n +6 >> /tmp/defs1.go && mv /tmp/defs1.go defs1_qnx_amd64.go
*/

// +godefs map struct_x86_64_fpu_registers [1024]byte

package runtime

/*
#include <signal.h>
#include <ucontext.h>
*/
import "C"

type reg C.X86_64_CPU_REGISTERS
type mcontext C.mcontext_t

type ucontext struct {
	uc_link     *ucontext
	uc_sigmask  sigset
	uc_stack    stackt
	uc_mcontext mcontext
}
