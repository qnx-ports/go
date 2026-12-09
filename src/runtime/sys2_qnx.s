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

// NOTE: The generated sys2_qnx_<arch>.s files are HAND-MAINTAINED. This
// template records the intended provenance (the //pull: lines name the
// original BSD sources), but mkall.sh no longer regenerates them:
// upstream deleted sys_openbsd2.go, the pull awk fatals on modern gawk,
// and the generated files carry qnx-specific hand edits. Edit the
// generated files directly and keep them in sync with this template by
// hand. See triage task B26.

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_amd64.h"

//pull: fcntl_trampoline

//pull: pipe2_trampoline

//pull: sched_yield_trampoline

//pull: pthread_attr_init_trampoline
//pull: pthread_attr_getstacksize_trampoline
//pull: pthread_attr_setdetachstate_trampoline
//pull: pthread_create

//pull: sigtramp
//pull: sigaction
//pull: sigaltstack_trampoline

//pull: thrkill_trampoline
//pull: getthrid_trampoline
//pull: raiseproc_trampoline
    
//pull: mstart_stub

//pull: usleep_trampoline
//pull: open_trampoline
