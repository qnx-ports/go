// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The QNX netpoller. Modeled on netpoll_aix.go/netpoll_solaris.go: a
// poll(2)-based implementation with a self-pipe for wakeups. QNX has no
// kqueue(2) and libc exports no kevent symbol, so the epoll-style
// readiness APIs are not available (see the kevent stub in
// syscall/syscall_qnx.go).

package runtime

import (
	"internal/runtime/atomic"
	"unsafe"
)

var (
	pfds    []pollfd
	pds     []*pollDesc
	mtxpoll mutex
	mtxset  mutex
	rdwake  int32
	wrwake  int32

	// netpollPollers counts BLOCKING netpoll calls (delay != 0) that are
	// currently holding (or about to acquire) mtxset across a poll(). A
	// non-blocking poll uses it to decide it can skip poll(2) because a
	// blocking poller covers the same set. See netpoll.
	netpollPollers atomic.Int32

	netpollWakeSig atomic.Uint32 // used to avoid duplicate calls of netpollBreak
)

func netpollinit() {
	// Create the pipe we use to wakeup poll.
	r, w, errno := nonblockingPipe()
	if errno != 0 {
		throw("netpollinit: failed to create pipe")
	}
	rdwake = r
	wrwake = w

	// Pre-allocate array of pollfd structures for poll.
	pfds = make([]pollfd, 1, 128)

	// Poll the read side of the pipe.
	pfds[0].Fd = rdwake
	pfds[0].Events = _POLLIN

	pds = make([]*pollDesc, 1, 128)
	pds[0] = nil
}

func netpollIsPollDescriptor(fd uintptr) bool {
	return fd == uintptr(rdwake) || fd == uintptr(wrwake)
}

// netpollwakeup writes on wrwake to wakeup poll before any changes.
//
// It must write unconditionally: a skip-if-flag-set optimization here
// deadlocks. Every caller (netpollopen, netpollclose, netpollarm) is
// about to block on mtxset, which a blocking poller holds across
// poll(2). If the write were skipped because an earlier update (whose
// byte has since been drained) set the flag, the system can reach a
// state where one poller sleeps in poll(-1) on an empty pipe, a second
// poller waits for mtxset while holding mtxpoll, and all updaters wait
// for mtxpoll: no one can ever write a wake byte. The extra bytes are
// harmless - netpoll drains the pipe to EOF on blocking rounds, and
// write never blocks (both ends are O_NONBLOCK); an EAGAIN here means
// the pipe still holds undrained wake bytes, which suffices.
func netpollwakeup() {
	b := [1]byte{0}
	write(uintptr(wrwake), unsafe.Pointer(&b[0]), 1)
}

func netpollopen(fd uintptr, pd *pollDesc) int32 {
	lock(&mtxpoll)
	netpollwakeup()

	lock(&mtxset)
	unlock(&mtxpoll)

	// We don't worry about pd.fdseq here,
	// as mtxset protects us from stale pollDescs.

	pd.user = uint32(len(pfds))
	pfds = append(pfds, pollfd{Fd: int32(fd)})
	pds = append(pds, pd)
	unlock(&mtxset)
	return 0
}

func netpollclose(fd uintptr) int32 {
	lock(&mtxpoll)
	netpollwakeup()

	lock(&mtxset)
	unlock(&mtxpoll)

	for i := 0; i < len(pfds); i++ {
		if pfds[i].Fd == int32(fd) {
			pfds[i] = pfds[len(pfds)-1]
			pfds = pfds[:len(pfds)-1]

			pds[i] = pds[len(pds)-1]
			pds[i].user = uint32(i)
			pds = pds[:len(pds)-1]
			break
		}
	}
	unlock(&mtxset)
	return 0
}

func netpollarm(pd *pollDesc, mode int) {
	lock(&mtxpoll)
	netpollwakeup()

	lock(&mtxset)
	unlock(&mtxpoll)

	switch mode {
	case 'r':
		pfds[pd.user].Events |= _POLLIN
	case 'w':
		pfds[pd.user].Events |= _POLLOUT
	}
	unlock(&mtxset)
}

// netpollBreak interrupts a poll.
func netpollBreak() {
	// Failing to cas indicates there is an in-flight wakeup, so we're done here.
	if !netpollWakeSig.CompareAndSwap(0, 1) {
		return
	}

	b := [1]byte{0}
	if write(uintptr(wrwake), unsafe.Pointer(&b[0]), 1) != 1 {
		// The wake byte did not make it into the pipe: undo the dedup flag
		// so a later break can retry, otherwise netpollBreak is locked out
		// forever and blocking pollers never see shortened deadlines. An
		// EAGAIN here actually means bytes are pending, but the cost of a
		// redundant break is small, so retry on any failure.
		netpollWakeSig.Store(0)
	}
}

// netpoll checks for ready network connections.
// Returns a list of goroutines that become runnable,
// and a delta to add to netpollWaiters.
// This must never return an empty list with a non-zero delta.
//
// delay < 0: blocks indefinitely
// delay == 0: does not block, just polls
// delay > 0: block for up to that many nanoseconds
func netpoll(delay int64) (gList, int32) {
	var timeout uintptr
	if delay < 0 {
		timeout = ^uintptr(0)
	} else if delay == 0 {
		// Non-blocking poll: QNX poll() accepts timeout == 0.
		// Callers (findRunnable/startTheWorldWithSema, checkdead,
		// sysmon, pollWait) use it to discover ready I/O; whether the
		// poll(2) call itself can be skipped is decided by the bail
		// logic below.
		timeout = 0
	} else if delay < 1e6 {
		timeout = 1
	} else if delay < 1e15 {
		timeout = uintptr(delay / 1e6)
	} else {
		// An arbitrary cap on how long to wait for a timer.
		// 1e9 ms == ~11.5 days.
		timeout = 1e9
	}
	if delay != 0 {
		// Only blocking pollers are counted: they are the pollers a
		// non-blocking poll must defer to (see the bail below), and
		// counting them is what the bail condition tests.
		netpollPollers.Add(1)
	}
retry:
	lock(&mtxpoll)
	// A non-blocking poll (delay==0) is opportunistic.
	if delay == 0 && netpollPollers.Load() > 0 {
		unlock(&mtxpoll)
		return gList{}, 0
	}
	lock(&mtxset)
	unlock(&mtxpoll)
	n, e := poll(&pfds[0], uintptr(len(pfds)), timeout)
	if n < 0 {
		if e != _EINTR {
			println("errno=", e, " len(pfds)=", len(pfds))
			throw("poll failed")
		}
		unlock(&mtxset)
		// If a timed sleep was interrupted, just return to
		// recalculate how long we should sleep now.
		if timeout > 0 {
			netpollPollers.Add(-1)
			return gList{}, 0
		}
		goto retry
	}
	// Check if some descriptors need to be changed
	if n != 0 && pfds[0].Revents&(_POLLIN|_POLLHUP|_POLLERR) != 0 {
		if delay != 0 {
			// A netpollwakeup could be picked up by a
			// non-blocking poll. Only clear the wakeup
			// if blocking.
			//
			// Drain to EOF, then reset the netpollBreak dedup
			// flag (order as in netpoll_aix; netpoll_kqueue
			// has no drain, kevent() consumes the pipe event).
			// A netpollBreak racing between the drain and the
			// reset sees the flag still set, skips its write,
			// and its shortened-deadline intent is lost until
			// some later break finds the flag reset. That is
			// bounded here: every pfds update (netpollopen,
			// netpollclose, netpollarm) writes its own wake
			// byte unconditionally since the pendingUpdates
			// removal, so the flag only ever covers timer
			// breaks, and the worst outcome is one stale
			// (too-long) timeout, not a lost event. Clearing
			// before the drain instead admits the mirror race
			// (a break that writes mid-drain has its byte
			// consumed here), so the order is a wash; keep
			// aix's, which is the shape this file was written
			// against and the one measured under HUNT-1.
			var b [1]byte
			for read(rdwake, unsafe.Pointer(&b[0]), 1) == 1 {
			}
			netpollWakeSig.Store(0)
		}
		// Still look at the other fds even if the mode may have
		// changed, as netpollBreak might have been called.
		n--
	}
	var toRun gList
	delta := int32(0)
	for i := 1; i < len(pfds) && n > 0; i++ {
		pfd := &pfds[i]

		var mode int32
		if pfd.Revents&(_POLLIN|_POLLHUP|_POLLERR) != 0 {
			mode += 'r'
			pfd.Events &= ^_POLLIN
		}
		if pfd.Revents&(_POLLOUT|_POLLHUP|_POLLERR) != 0 {
			mode += 'w'
			pfd.Events &= ^_POLLOUT
		}
		if mode != 0 {
			pds[i].setEventErr(pfd.Revents == _POLLERR, 0)
			delta += netpollready(&toRun, pds[i], mode)
			n--
		}
	}
	unlock(&mtxset)
	if delay != 0 {
		netpollPollers.Add(-1)
	}
	return toRun, delta
}
