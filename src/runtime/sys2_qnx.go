//go:build ignore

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

// NOTE: The generated sys2_qnx_<arch>.go files are HAND-MAINTAINED. This
// template records the intended provenance (the //pull: lines name the
// original BSD sources), but mkall.sh no longer regenerates them:
// upstream deleted sys_openbsd2.go, the pull awk fatals on modern gawk,
// and the generated files carry qnx-specific hand edits. Edit the
// generated files directly and keep them in sync with this template by
// hand. See triage task B26.

package runtime

import (
	"internal/abi"
	"unsafe"
)

//pull: fcntl

//pull: pipe2

//pull: pthread_attr_init
//pull: pthread_attr_getstacksize
//pull: pthread_attr_setdetachstate
//pull: pthread_attr_destroy
//pull: pthread_create

//pull: sigaction
//pull: sigaltstack

//pull: thrkill
//pull: getthrid
//pull: raiseproc

//pull: usleep
//pull: open
