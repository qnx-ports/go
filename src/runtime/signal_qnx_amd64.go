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
	"unsafe"
)

type sigctxt struct {
	info *siginfo
	ctxt unsafe.Pointer
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) regs() *reg {
	return (*reg)(unsafe.Pointer(&(*ucontext)(c.ctxt).uc_mcontext))
}

func (c *sigctxt) rax() uint64 { return c.regs().Rax }
func (c *sigctxt) rbx() uint64 { return c.regs().Rbx }
func (c *sigctxt) rcx() uint64 { return c.regs().Rcx }
func (c *sigctxt) rdx() uint64 { return c.regs().Rdx }
func (c *sigctxt) rdi() uint64 { return c.regs().Rdi }
func (c *sigctxt) rsi() uint64 { return c.regs().Rsi }
func (c *sigctxt) rbp() uint64 { return c.regs().Rbp }
func (c *sigctxt) rsp() uint64 { return c.regs().Rsp }
func (c *sigctxt) r8() uint64  { return c.regs().R8 }
func (c *sigctxt) r9() uint64  { return c.regs().R9 }
func (c *sigctxt) r10() uint64 { return c.regs().R10 }
func (c *sigctxt) r11() uint64 { return c.regs().R11 }
func (c *sigctxt) r12() uint64 { return c.regs().R12 }
func (c *sigctxt) r13() uint64 { return c.regs().R13 }
func (c *sigctxt) r14() uint64 { return c.regs().R14 }
func (c *sigctxt) r15() uint64 { return c.regs().R15 }

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) rip() uint64 { return c.regs().Rip }

func (c *sigctxt) rflags() uint64  { return c.regs().Rflags }
func (c *sigctxt) cs() uint64      { return uint64(c.regs().Cs) }
func (c *sigctxt) fs() uint64      { return uint64(0) }
func (c *sigctxt) gs() uint64      { return uint64(0) }
func (c *sigctxt) sigcode() uint64 { return uint64(c.info.si_code) }
func (c *sigctxt) sigaddr() uint64 { return c.info.si_addr }

func (c *sigctxt) set_rip(x uint64)     { c.regs().Rip = x }
func (c *sigctxt) set_rsp(x uint64)     { c.regs().Rsp = x }
func (c *sigctxt) set_sigcode(x uint64) { c.info.si_code = int32(x) }
func (c *sigctxt) set_sigaddr(x uint64) {
	c.info.si_addr = x
}
