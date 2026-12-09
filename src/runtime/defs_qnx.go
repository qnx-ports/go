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
Input to cgo -cdefs. This is the architecture-independent half; the
arch-specific half (reg, mcontext, ucontext) lives in defs_qnx_amd64.go /
defs_qnx_arm64.go, which are also cgo inputs (//go:build ignore), following
the defs_netbsd.go/defs_netbsd_amd64.go pattern. cgo -godefs emits one
package block per input file, so regeneration concatenates two runs
(the second block's 5-line header is dropped):

GOOS=qnx GOARCH=amd64 CC=ntox86_64-gcc sh -c 'go tool cgo -godefs defs_qnx.go > /tmp/defs1.go && go tool cgo -godefs defs_qnx_amd64.go | tail -n +6 >> /tmp/defs1.go && gofmt -w /tmp/defs1.go && mv /tmp/defs1.go defs1_qnx_amd64.go'

GOOS=qnx GOARCH=arm64 CC=ntoaarch64-gcc sh -c 'go tool cgo -godefs defs_qnx.go > /tmp/defs1.go && go tool cgo -godefs defs_qnx_arm64.go | tail -n +6 >> /tmp/defs1.go && gofmt -w /tmp/defs1.go && mv /tmp/defs1.go defs1_qnx_arm64.go'

(On a native QNX host CC=cc works for the matching GOARCH.) The same
flow is scripted by runtime/mkall.sh, which is the canonical entry
point.
*/

package runtime

/*
#include <errno.h>
#include <fcntl.h>
#include <pthread.h>
#include <signal.h>
#include <time.h>
#include <ucontext.h>
#include <sys/mman.h>
#include <sys/poll.h>
#include <sys/time.h>
*/
import "C"
import "unsafe"

const (
	_EINTR      = C.EINTR
	_EFAULT     = C.EFAULT
	_EAGAIN     = C.EAGAIN
	_ETIMEDOUT  = C.ETIMEDOUT
	_ENOMEM_QNX = C.ENOMEM

	_PROT_NONE  = C.PROT_NONE
	_PROT_READ  = C.PROT_READ
	_PROT_WRITE = C.PROT_WRITE

	_POSIX_MADV_DONTNEED = C.POSIX_MADV_DONTNEED

	_NOFD        = C.NOFD
	_MAP_PRIVATE = C.MAP_PRIVATE
	_MAP_ANON    = C.MAP_ANON
	_MAP_FIXED   = C.MAP_FIXED

	_MADV_DONTNEED = C.POSIX_MADV_DONTNEED
	_MADV_FREE     = C.POSIX_MADV_DONTNEED

	_O_WRONLY   = C.O_WRONLY
	_O_NONBLOCK = C.O_NONBLOCK
	_O_CREAT    = C.O_CREAT
	_O_TRUNC    = C.O_TRUNC
	_O_CLOEXEC  = C.O_CLOEXEC
	_F_GETFL    = C.F_GETFL
	_F_SETFL    = C.F_SETFL

	_POLLIN  = C.POLLIN
	_POLLOUT = C.POLLOUT
	_POLLHUP = C.POLLHUP
	_POLLERR = C.POLLERR

	_SIGHUP    = C.SIGHUP
	_SIGINT    = C.SIGINT
	_SIGQUIT   = C.SIGQUIT
	_SIGILL    = C.SIGILL
	_SIGTRAP   = C.SIGTRAP
	_SIGIOT    = C.SIGIOT
	_SIGABRT   = C.SIGABRT
	_SIGEMT    = C.SIGEMT
	_SIGDEADLK = C.SIGDEADLK
	_SIGFPE    = C.SIGFPE
	_SIGKILL   = C.SIGKILL
	_SIGBUS    = C.SIGBUS
	_SIGSEGV   = C.SIGSEGV
	_SIGSYS    = C.SIGSYS
	_SIGPIPE   = C.SIGPIPE
	_SIGALRM   = C.SIGALRM
	_SIGTERM   = C.SIGTERM
	_SIGUSR1   = C.SIGUSR1
	_SIGUSR2   = C.SIGUSR2
	_SIGCHLD   = C.SIGCHLD
	_SIGCLD    = C.SIGCLD
	_SIGPWR    = C.SIGPWR
	_SIGWINCH  = C.SIGWINCH
	_SIGURG    = C.SIGURG
	_SIGPOLL   = C.SIGPOLL
	_SIGIO     = C.SIGIO
	_SIGSTOP   = C.SIGSTOP
	_SIGTSTP   = C.SIGTSTP
	_SIGCONT   = C.SIGCONT
	_SIGTTIN   = C.SIGTTIN
	_SIGTTOU   = C.SIGTTOU
	_SIGVTALRM = C.SIGVTALRM
	_SIGPROF   = C.SIGPROF
	_SIGXCPU   = C.SIGXCPU
	_SIGXFSZ   = C.SIGXFSZ
	_SIGDOOM   = C.SIGDOOM

	_SIGSELECT   = C.SIGSELECT
	_SIG_UNBLOCK = C.SIG_UNBLOCK
	_SIG_SETMASK = C.SIG_SETMASK
	_NSIG        = C._NSIG
	_SS_DISABLE  = C.SS_DISABLE
	_SI_USER     = C.SI_USER
	_SA_SIGINFO  = C.SA_SIGINFO
	_SA_ONSTACK  = C.SA_ONSTACK
	_FPE_INTDIV  = C.FPE_INTDIV
	_FPE_INTOVF  = C.FPE_INTOVF
	_BUS_ADRERR  = C.BUS_ADRERR
	_SEGV_MAPERR = C.SEGV_MAPERR
	_SEGV_ACCERR = C.SEGV_ACCERR

	_PTHREAD_CREATE_DETACHED = C.PTHREAD_CREATE_DETACHED

	_ITIMER_PROF = C.ITIMER_PROF

	_CLOCK_REALTIME          = C.CLOCK_REALTIME
	_CLOCK_MONOTONIC         = C.CLOCK_MONOTONIC
	_CLOCK_THREAD_CPUTIME_ID = C.CLOCK_THREAD_CPUTIME_ID
	_SIGEV_SIGNAL_THREAD     = C.SIGEV_SIGNAL_THREAD

	// Guards for the hand-written mirrors below (runtime uses these types
	// with the plain int/int32 signatures that the Linux runtime uses).
	// Use conversion syntax in unsafe.Sizeof: godefs expands C scalar types
	// in the emitted text, and unsafe.Sizeof(scalar{}) is invalid Go.
	_SIZEOF_TIMER_T = unsafe.Sizeof(C.timer_t(0))
)

type sigset C.sigset_t
type pthread C.pthread_t
type pthreadmutex C.pthread_mutex_t
type pthreadcond C.pthread_cond_t
type pthreadmutexattr C.pthread_mutexattr_t
type pthreadcondattr C.pthread_condattr_t
type time C.time_t
type suseconds C.suseconds_t
type timespec C.struct_timespec
type pollfd C.struct_pollfd

// pthreadattr must be large enough for pthread_attr_t; the runtime
// only ever passes it by pointer to libc. The QNX 7 layout (64 bytes)
// is too small for QNX 8, where sizeof(pthread_attr_t) == 104; an
// undersized struct causes pthread_attr_init to corrupt the stack and
// libc to free() garbage. check_defs guards the assumption.
type pthreadattr struct {
	_ uint64
	_ [96]byte
}
type schedparam C.struct___sched_param

type stackt struct {
	ss_sp    uintptr
	ss_size  uintptr
	ss_flags uint32
}

type siginfo struct {
	si_signo int32
	si_code  int32
	si_errno int32
	pad1     [4]byte
	si_fltno int32
	pad2     [4]byte
	si_fltip uint64
	si_addr  uint64
	pad3     [8]byte
}

type sigactiont struct {
	sa_sigaction uintptr
	sa_flags     int32
	sa_mask      sigset
}

type timeval struct {
	tv_sec  int64
	tv_usec int32
}

func (tv *timeval) set_usec(x int32) {
	tv.tv_usec = x
}

type itimerval struct {
	it_interval timeval
	it_value    timeval
}

// Per-thread CPU profiling support. QNX 8 has no setitimer(ITIMER_PROF)
// (returns EINVAL), but timer_create(CLOCK_THREAD_CPUTIME_ID) with
// SIGEV_SIGNAL_THREAD fires on the creating thread's own CPU time and
// delivers SIGPROF to exactly that thread, which is what the runtime's
// CPU profiler needs (see setThreadCPUProfiler in os_qnx.go).

type itimerspec struct {
	it_value    timespec
	it_interval timespec
}

func (ts *timespec) setNsec(x int64) {
	ts.Sec = x / 1e9
	ts.Nsec = x % 1e9
}

// sigevent mirrors struct sigevent from <sys/siginfo.h>:
//
//	struct sigevent {
//	    int sigev_notify;
//	    union { int signo; int coid; int id;
//	              void (*notify)(union sigval); ... } u1;   /* 8 bytes */
//	    union sigval value;                                  /* 8 bytes */
//	    union { struct { short code; short priority; };
//	              pthread_attr_t *attr; int memop; } u2;     /* 8 bytes */
//	};
//
// The runtime only writes notify+signo, so the pointer-sized unions are
// mirrored as opaque fields. Both qnx/amd64 and qnx/arm64 are LP64 LE, so
// the layout is identical and the int member sits at the start of its union.
type sigevent struct {
	sigev_notify int32
	_            int32   // alignment padding ahead of the 8-byte union
	signo        int32   // int member of __sigev_un1 (low half on LE)
	_            int32   // rest of __sigev_un1
	sigval       [8]byte // union sigval; unused, zeroed
	__sigev_un2  [8]byte // unused, zeroed
}

func check_defs() {
	if _ENOMEM_QNX != _ENOMEM {
		invalid_def()
	}
	if _SIZEOF_TIMER_T != 4 {
		invalid_def()
	}
	if unsafe.Sizeof(sigevent{}) != 32 {
		invalid_def()
	}
	if unsafe.Sizeof(itimerspec{}) != 32 {
		invalid_def()
	}
	if unsafe.Sizeof(pthreadattr{}) != 104 {
		invalid_def()
	}
}

// invalid_def aborts the process when check_defs finds that the generated
// constants or the hand-mirrored layouts above do not match the QNX headers
// this runtime was built against. Called only from check_defs at startup.
//
//go:nosplit
func invalid_def() {
	throw("runtime definitions invalid for this QNX release")
}
