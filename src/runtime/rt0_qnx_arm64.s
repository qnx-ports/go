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

#include "textflag.h"

TEXT _rt0_arm64_qnx(SB),NOSPLIT,$0
	JMP	_rt0_arm64(SB)

TEXT _rt0_arm64_qnx_lib(SB),NOSPLIT,$184
	// The QNX dynamic linker invokes .init_array constructors with no
	// arguments (verified on target), unlike Linux where glibc passes
	// argc/argv/envp in R0/R1/R2. _rt0_arm64_lib captures R0/R1, so
	// hand it an empty, NULL-terminated argv instead of the garbage the
	// constructor call leaves in the registers. os.Args and os.Environ
	// are therefore empty in c-archive/c-shared binaries on QNX.
	MOVD	$0, R0
	MOVD	$nullvec<>(SB), R1
	JMP	_rt0_arm64_lib(SB)

DATA nullvec<>+0x00(SB)/8, $0
DATA nullvec<>+0x08(SB)/8, $0
GLOBL nullvec<>(SB), RODATA|NOPTR, $16
