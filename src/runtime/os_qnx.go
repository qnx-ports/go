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
	"internal/abi"
	"internal/runtime/atomic"
	"unsafe"
)

// setThreadCPUProfiler enables or disables CPU profiling for the current M.
//
// QNX 8 has no process-wide CPU profiling timer (setitimer(ITIMER_PROF)
// returns EINVAL), so each M arms its own CLOCK_THREAD_CPUTIME_ID interval
// timer with SIGEV_SIGNAL_THREAD delivery: it fires once per 1/hz of this
// thread's own CPU time and interrupts exactly this thread. This mirrors the
// per-thread profiler Go uses on Linux (os_linux.go setThreadCPUProfiler).
func setThreadCPUProfiler(hz int32) {
	mp := getg().m
	mp.profilehz = hz

	// Destroy any active timer.
	if mp.profileTimerValid.Load() {
		timerid := mp.profileTimer
		mp.profileTimerValid.Store(false)
		mp.profileTimer = 0

		ret := timer_delete(timerid)
		if ret != 0 {
			print("runtime: failed to disable profiling timer; timer_delete(", timerid, ") errno=", -ret, "\n")
			throw("timer_delete")
		}
	}

	if hz == 0 {
		return
	}

	// Randomize the initial delay over (0, 1/hz] so that threads doing only a
	// fraction of a period of work are sampled proportionally; same rationale
	// as the Linux implementation.
	spec := new(itimerspec)
	spec.it_value.setNsec(1 + int64(cheaprandn(uint32(1e9/hz))))
	spec.it_interval.setNsec(1e9 / int64(hz))

	var timerid int32
	var sevp sigevent
	sevp.sigev_notify = _SIGEV_SIGNAL_THREAD
	sevp.signo = _SIGPROF
	ret := timer_create(_CLOCK_THREAD_CPUTIME_ID, &sevp, &timerid)
	if ret != 0 {
		// There is no fallback profiler on QNX (no ITIMER_PROF); report it
		// once per thread rather than killing the program.
		print("runtime: failed to create profiling timer; timer_create errno=", -ret, "; CPU profiling unavailable\n")
		return
	}

	ret = timer_settime(timerid, 0, spec, nil)
	if ret != 0 {
		print("runtime: failed to configure profiling timer; timer_settime(", timerid, ") errno=", -ret, "\n")
		timer_delete(timerid)
		throw("timer_settime")
	}

	mp.profileTimer = timerid
	mp.profileTimerValid.Store(true)
}

type mOS struct {
	initialized bool
	sem         semt

	// Per-M CPU profiling timer (a QNX kernel timer object), armed by
	// setThreadCPUProfiler with CLOCK_THREAD_CPUTIME_ID + SIGEV_SIGNAL_THREAD.
	// Only the owning thread reads/writes these except for the atomic loads.
	profileTimer      int32
	profileTimerValid atomic.Bool
}

//go:nosplit
func semacreate(mp *m) {
	if mp.initialized {
		return
	}
	mp.initialized = true
	if err := sem_init(&mp.sem, 0, 0); err != 0 {
		print("runtime: sem_init failed, errno ", -err, "\n")
		throw("sem_init")
	}
}

//go:nosplit
func semasleep(ns int64) int32 {
	g := getg()
	mp := g.m
	if g == mp.gsignal {
		// libcCall is not safe to use from the signal stack here.
		throw("semasleep on signal stack")
	}
	if ns < 0 {
		for {
			switch ret := sem_wait(&mp.sem); ret {
			case 0:
				return 0
			case -_EINTR:
				continue
			default:
				print("runtime: sem_wait failed, errno ", -ret, "\n")
				throw("sem_wait")
			}
		}
	}
	start := nanotime()
	for {
		remaining := ns - (nanotime() - start)
		if remaining <= 0 {
			return -1
		}
		// sem_timedwait takes an absolute CLOCK_REALTIME deadline.
		sec, nsec := walltime()
		abs := remaining + sec*1e9 + int64(nsec)
		var ts timespec
		ts.Sec = abs / 1e9
		ts.Nsec = abs % 1e9
		switch ret := sem_timedwait(&mp.sem, &ts); ret {
		case 0:
			return 0
		case -_ETIMEDOUT:
			return -1
		case -_EINTR:
			continue
		default:
			print("runtime: sem_timedwait failed, errno ", -ret, "\n")
			throw("sem_timedwait")
		}
	}
}

//go:nosplit
func semawakeup(mp *m) {
	if err := sem_post(&mp.sem); err != 0 {
		print("runtime: sem_post failed, errno ", -err, "\n")
		throw("sem_post")
	}
}

func goenvs() {
	goenvs_unix()
}

func mpreinit(mp *m) {
	mp.gsignal = malg(32 * 1024)
	mp.gsignal.m = mp
}

func minit() {
	minitSignalStack()
	minitSignalMask()
	// thrkill (used by signalM/preemptM) takes a kernel thread id, so
	// procid must be getthrid() (as on OpenBSD), not a pthread_self()
	// handle. Using a pthread_t here made every per-thread signal go to
	// a bogus tid, silently dropping async preemption and stalling GC
	// stop-the-world.
	getg().m.procid = uint64(getthrid())
}

func unminit() {
	unminitSignals()
	getg().m.procid = 0
}

func mdestroy(mp *m) {
	// QNX timer objects outlive their creating thread; delete a still-armed
	// profiling timer so an exiting M cannot leak one whose target tid may
	// later be reused by an unrelated thread.
	if mp.profileTimerValid.Load() {
		mp.profileTimerValid.Store(false)
		timer_delete(mp.profileTimer)
		mp.profileTimer = 0
	}
}

func newosproc(mp *m) {
	if false {
		print("newosproc m=", mp, " g=", mp.g0, " id=", mp.id, " ostk=", &mp, "\n")
	}

	// Initialize an attribute object.
	var attr pthreadattr
	var err int32
	err = pthread_attr_init(&attr)
	if err != 0 {
		writeErrStr(failthreadcreate)
		exit(1)
	}

	// Find out OS stack size for our own stack guard.
	var stacksize uintptr
	if pthread_attr_getstacksize(&attr, &stacksize) != 0 {
		writeErrStr(failthreadcreate)
		exit(1)
	}
	mp.g0.stack.hi = stacksize // for mstart

	// Tell the pthread library we won't join with this thread.
	if pthread_attr_setdetachstate(&attr, _PTHREAD_CREATE_DETACHED) != 0 {
		writeErrStr(failthreadcreate)
		exit(1)
	}

	// Finally, create the thread. It starts at mstart_stub, which does some low-level
	// setup and then calls mstart.
	var oset sigset
	sigprocmask(_SIG_SETMASK, &sigset_all, &oset)
	err = retryOnEAGAIN(func() int32 {
		return pthread_create(&attr, abi.FuncPCABI0(mstart_stub), unsafe.Pointer(mp))
	})
	sigprocmask(_SIG_SETMASK, &oset, nil)
	if err != 0 {
		writeErrStr(failthreadcreate)
		exit(1)
	}

	pthread_attr_destroy(&attr)
}

// glue code to call mstart from pthread_create.
func mstart_stub()

var sigset_all = sigset(^uint64(0))

// setProcessCPUProfiler arms or stops the CPU profiling signal source.
// The shared setProcessCPUProfilerTimer (signal_unix.go) installs the SIGPROF
// handler and calls setitimer(ITIMER_PROF); QNX 8 rejects ITIMER_PROF with
// EINVAL and the runtime ignores that error, so arming the actual timer is a
// no-op here and sampling is done per-M by setThreadCPUProfiler (mirroring
// how the Linux runtime combines both mechanisms).
func setProcessCPUProfiler(hz int32) {
	setProcessCPUProfilerTimer(hz)
}

var urandom_dev = []byte("/dev/random\x00")

func readRandom(r []byte) int {
	// Note that all supported Linux kernels should provide AT_RANDOM which
	// populates startupRand, so this fallback should be unreachable.
	fd := open(&urandom_dev[0], 0 /* O_RDONLY */, 0)
	n := read(fd, unsafe.Pointer(&r[0]), int32(len(r)))
	closefd(fd)
	return int(n)
}

//go:nosplit
//go:nowritebarrierrec
func getsig(i uint32) uintptr {
	var sa sigactiont
	sigaction(i, nil, &sa)
	return sa.sa_sigaction
}

//go:nosplit
//go:nowritebarrierrec
func setsigstack(i uint32) {
	throw("setsigstack")
}

//go:nosplit
//go:nowritebarrierrec
func setsig(i uint32, fn uintptr) {
	// QNX does not allow catching SIGNULL (0), SIGKILL (9),
	// SIGSTOP (23) or SIGDOOM (32): sigaction fails with EINVAL.
	// There are also no signals at or beyond _NSIG (57).
	if i == 0 || i == 9 || i == 23 || i == 32 || i >= _NSIG {
		return
	}
	var sa sigactiont
	sa.sa_flags = _SA_SIGINFO | _SA_ONSTACK
	sa.sa_mask = sigset_all
	if fn == abi.FuncPCABIInternal(sighandler) { // abi.FuncPCABIInternal(sighandler) matches the callers in signal_unix.go
		fn = abi.FuncPCABI0(sigtramp)
	}
	sa.sa_sigaction = fn
	sigaction(i, &sa, nil)
}
func sigtramp()

// sigPerThreadSyscall is only used on linux, so we assign a bogus signal
// number.
const sigPerThreadSyscall = 1 << 31

//go:nosplit
func validSIGPROF(mp *m, c *sigctxt) bool {
	// SIGEV_SIGNAL_THREAD timer signals arrive with si_code 0 (not SI_TIMER),
	// and unlike Linux there is no competing process-wide ITIMER_PROF that
	// could double-count, so every SIGPROF is a legitimate sample.
	return true
}

//go:nosplit
func raise(sig uint32) {
	thrkill(getthrid(), int(sig))
}

func signalM(mp *m, sig int) {
	thrkill(int32(mp.procid), sig)
}

//go:nosplit
func (c *sigctxt) fixsigcode(sig uint32) {
}

//go:nosplit
func setSignalstackSP(s *stackt, sp uintptr) {
	s.ss_sp = sp
}

//go:nosplit
func runPerThreadSyscall() {
	throw("runPerThreadSyscall only valid on linux")
}

//go:nosplit
//go:nowritebarrierrec
func sigaddset(mask *sigset, i int) {
	*mask |= 1 << (uint32(i) - 1)
}

func sigdelset(mask *sigset, i int) {
	*mask &^= 1 << (uint32(i) - 1)
}

//go:nosplit
func usleep_no_g(usec uint32) {
	usleep(usec)
}

func closefd(fd int32) int32
func exitThread(wait *atomic.Uint32)
func exit(code int32)

//go:noescape
//go:nosplit
func write1(fd uintptr, p unsafe.Pointer, n int32) int32

//go:noescape
//go:nosplit
func read(fd int32, p unsafe.Pointer, n int32) int32

func osinit() {
	check_defs() // generated in defs1_qnx_*.go; throws if defs diverged from headers
	numCPUStartup = getCPUCount()
	if physPageSize == 0 {
		physPageSize = getPageSize()
	}
}

func getPageSize() uintptr {
	p := sysconf(_SC_PAGESIZE)
	if p <= 0 {
		p = 4096
	}
	return uintptr(p)
}

// libpreinit is the -buildmode=c-archive/c-shared pre-init hook.
// QNX needs no special handling (unlike AIX function descriptors).
func libpreinit() {}

func newosproc0(stacksize uintptr, fn unsafe.Pointer) {
	throw("bad newosproc0")
}

// getCPUCount reports the number of processors currently online.
func getCPUCount() int32 {
	n := sysconf(_SC_NPROCESSORS_ONLN)
	if n <= 0 {
		return 1
	}
	return int32(n)
}

const (
	_SC_NPROCESSORS_ONLN = 91 // from QNX SDP 8.0 <confname.h>
	_SC_PAGESIZE         = 11 // from QNX SDP 8.0 <confname.h>
)

//go:noescape
func sysconf(name int32) int64
