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

TEXT _rt0_amd64_qnx(SB),NOSPLIT,$-8
	JMP	_rt0_amd64(SB)

TEXT _rt0_amd64_qnx_lib(SB),NOSPLIT,$0
	// The QNX dynamic linker invokes .init_array constructors with no
	// arguments (verified on target), unlike Linux where glibc passes
	// argc/argv/envp in DI/SI/DX. _rt0_amd64_lib captures DI/SI, so
	// hand it an empty, NULL-terminated argv instead of the garbage the
	// constructor call leaves in the registers. os.Args and os.Environ
	// are therefore empty in c-archive/c-shared binaries on QNX.
	MOVL	$0, DI
	LEAQ	nullvec<>(SB), SI
	JMP	_rt0_amd64_lib(SB)

DATA nullvec<>+0x00(SB)/8, $0
DATA nullvec<>+0x08(SB)/8, $0
GLOBL nullvec<>(SB), RODATA|NOPTR, $16
