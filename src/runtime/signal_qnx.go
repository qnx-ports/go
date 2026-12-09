//go:build qnx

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

// sigtable is shared by both qnx architectures: QNX defines identical
// signal semantics on amd64 and arm64 (both SDP trees carry the same
// <signal.h> table). Split it back out per-arch if that ever diverges.
var sigtable = [...]sigTabT{
	/* 0 */ {0, "SIGNONE: no trap"},
	/* 1 */ {_SigNotify + _SigKill, "SIGHUP: terminal line hangup"},
	/* 2 */ {_SigNotify + _SigKill, "SIGINT: interrupt"},
	/* 3 */ {_SigNotify + _SigThrow, "SIGQUIT: quit"},
	/* 4 */ {_SigThrow + _SigUnblock, "SIGILL: illegal instruction"},
	/* 5 */ {_SigThrow + _SigUnblock, "SIGTRAP: trace trap"},
	/* 6 */ {_SigNotify + _SigThrow, "SIGABRT: abort"},
	/* 7 */ {_SigThrow, "SIGEMT: emulate instruction executed"},
	/* 8 */ {_SigPanic + _SigUnblock, "SIGFPE: floating-point exception"},
	/* 9 */ {0, "SIGKILL: kill"},
	/* 10 */ {_SigPanic + _SigUnblock, "SIGBUS: bus error"},
	/* 11 */ {_SigPanic + _SigUnblock, "SIGSEGV: segmentation violation"},
	/* 12 */ {_SigNotify, "SIGSYS: bad system call"}, // see golang.org/issues/15204
	/* 13 */ {_SigNotify, "SIGPIPE: write to broken pipe"},
	/* 14 */ {_SigNotify, "SIGALRM: alarm clock"},
	/* 15 */ {_SigNotify + _SigKill, "SIGTERM: termination"},
	/* 16 */ {_SigNotify, "SIGUSR1: user-defined signal 1"},
	/* 17 */ {_SigNotify, "SIGUSR2: user-defined signal 2"},
	/* 18 */ {_SigNotify + _SigUnblock + _SigIgn, "SIGCHLD: child status has changed"},
	/* 19 */ {_SigNotify + _SigDefault + _SigIgn, "SIGPWR: power-fail restart"},
	/* 20 */ {_SigNotify + _SigIgn, "SIGWINCH: window size change"},
	/* 21 */ {_SigNotify + _SigIgn, "SIGURG: urgent condition on socket"},
	/* 22 */ {_SigNotify + _SigIgn, "SIGIO: i/o now possible"},
	/* 23 */ {0, "SIGSTOP: stop"},
	/* 24 */ {_SigNotify + _SigDefault + _SigIgn, "SIGTSTP: keyboard stop"},
	/* 25 */ {_SigNotify + _SigDefault + _SigIgn, "SIGCONT: continue after stop"},
	/* 26 */ {_SigNotify + _SigDefault + _SigIgn, "SIGTTIN: background read from tty"},
	/* 27 */ {_SigNotify + _SigDefault + _SigIgn, "SIGTTOU: background write to tty"},
	/* 28 */ {_SigNotify, "SIGVTALRM: virtual alarm clock"},
	/* 29 */ {_SigNotify + _SigUnblock, "SIGPROF: profiling alarm clock"},
	/* 30 */ {_SigNotify, "SIGXCPU: cpu limit exceeded"},
	/* 31 */ {_SigNotify, "SIGXFSZ: file size limit exceeded"},
	/* 32 */ {0, "SIGDOOM: target thread unable to process signal"}, // QNX refuses to install a handler for SIGDOOM
	/* 33 */ {0, "unused signal"},
	/* 34 */ {0, "unused signal"},
	/* 35 */ {0, "unused signal"},
	/* 36 */ {0, "unused signal"},
	/* 37 */ {0, "unused signal"},
	/* 38 */ {0, "unused signal"},
	/* 39 */ {0, "unused signal"},
	/* 40 */ {0, "unused signal"},
	// SIGRTMIN is 41 and SIGRTMAX is 56 in QNX Neutrino (see <signal.h>).
	/* 41 */ {_SigNotify, "SIGRTMIN: real-time signal"},
	/* 42 */ {_SigNotify, "SIGRTMIN+1: real-time signal"},
	/* 43 */ {_SigNotify, "SIGRTMIN+2: real-time signal"},
	/* 44 */ {_SigNotify, "SIGRTMIN+3: real-time signal"},
	/* 45 */ {_SigNotify, "SIGRTMIN+4: real-time signal"},
	/* 46 */ {_SigNotify, "SIGRTMIN+5: real-time signal"},
	/* 47 */ {_SigNotify, "SIGRTMIN+6: real-time signal"},
	/* 48 */ {_SigNotify, "SIGRTMIN+7: real-time signal"},
	/* 49 */ {_SigNotify, "SIGRTMIN+8: real-time signal"},
	/* 50 */ {_SigNotify, "SIGRTMIN+9: real-time signal"},
	/* 51 */ {_SigNotify, "SIGRTMIN+10: real-time signal"},
	/* 52 */ {_SigNotify, "SIGRTMIN+11: real-time signal"},
	/* 53 */ {_SigNotify, "SIGRTMIN+12: real-time signal"},
	/* 54 */ {_SigNotify, "SIGRTMIN+13: real-time signal"},
	/* 55 */ {_SigNotify, "SIGRTMIN+14: real-time signal"},
	/* 56 */ {_SigNotify, "SIGRTMIN+15: real-time signal"},
}
