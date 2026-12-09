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

// sigctxt accessors for the aarch64 QNX mcontext. The shared signal_arm64.go
// supplies dumpregs/preparePanic/etc.; this only maps them onto ucontext.
//
//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) regs() *reg {
	return (*reg)(unsafe.Pointer(&(*ucontext)(c.ctxt).uc_mcontext))
}
func (c *sigctxt) r0() uint64           { return c.regs().Gpr[0] }
func (c *sigctxt) r1() uint64           { return c.regs().Gpr[1] }
func (c *sigctxt) r2() uint64           { return c.regs().Gpr[2] }
func (c *sigctxt) r3() uint64           { return c.regs().Gpr[3] }
func (c *sigctxt) r4() uint64           { return c.regs().Gpr[4] }
func (c *sigctxt) r5() uint64           { return c.regs().Gpr[5] }
func (c *sigctxt) r6() uint64           { return c.regs().Gpr[6] }
func (c *sigctxt) r7() uint64           { return c.regs().Gpr[7] }
func (c *sigctxt) r8() uint64           { return c.regs().Gpr[8] }
func (c *sigctxt) r9() uint64           { return c.regs().Gpr[9] }
func (c *sigctxt) r10() uint64          { return c.regs().Gpr[10] }
func (c *sigctxt) r11() uint64          { return c.regs().Gpr[11] }
func (c *sigctxt) r12() uint64          { return c.regs().Gpr[12] }
func (c *sigctxt) r13() uint64          { return c.regs().Gpr[13] }
func (c *sigctxt) r14() uint64          { return c.regs().Gpr[14] }
func (c *sigctxt) r15() uint64          { return c.regs().Gpr[15] }
func (c *sigctxt) r16() uint64          { return c.regs().Gpr[16] }
func (c *sigctxt) r17() uint64          { return c.regs().Gpr[17] }
func (c *sigctxt) r18() uint64          { return c.regs().Gpr[18] }
func (c *sigctxt) r19() uint64          { return c.regs().Gpr[19] }
func (c *sigctxt) r20() uint64          { return c.regs().Gpr[20] }
func (c *sigctxt) r21() uint64          { return c.regs().Gpr[21] }
func (c *sigctxt) r22() uint64          { return c.regs().Gpr[22] }
func (c *sigctxt) r23() uint64          { return c.regs().Gpr[23] }
func (c *sigctxt) r24() uint64          { return c.regs().Gpr[24] }
func (c *sigctxt) r25() uint64          { return c.regs().Gpr[25] }
func (c *sigctxt) r26() uint64          { return c.regs().Gpr[26] }
func (c *sigctxt) r27() uint64          { return c.regs().Gpr[27] }
func (c *sigctxt) r28() uint64          { return c.regs().Gpr[28] }
func (c *sigctxt) r29() uint64          { return c.regs().Gpr[29] }
func (c *sigctxt) lr() uint64           { return c.regs().Gpr[30] }
func (c *sigctxt) sp() uint64           { return c.regs().Gpr[31] }
func (c *sigctxt) pc() uint64           { return c.regs().Elr }
func (c *sigctxt) fault() uintptr       { return uintptr(c.info.si_addr) }
func (c *sigctxt) sigcode() uint64      { return uint64(c.info.si_code) }
func (c *sigctxt) sigaddr() uint64      { return c.info.si_addr }
func (c *sigctxt) set_pc(x uint64)      { c.regs().Elr = x }
func (c *sigctxt) set_sp(x uint64)      { c.regs().Gpr[31] = x }
func (c *sigctxt) set_lr(x uint64)      { c.regs().Gpr[30] = x }
func (c *sigctxt) set_r28(x uint64)     { c.regs().Gpr[28] = x }
func (c *sigctxt) set_sigcode(x uint64) { c.info.si_code = int32(x) }
func (c *sigctxt) set_sigaddr(x uint64) { c.info.si_addr = x }
