// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build dragonfly || freebsd || netbsd || openbsd || solaris || qnx

package runtime

import (
	"unsafe"
)

// Don't split the stack as this function may be invoked without a valid G,
// which prevents us from allocating more stack.
//
//go:nosplit
func sysAllocOS(n uintptr, _ string) unsafe.Pointer {
	v, err := mmap(nil, n, _PROT_READ|_PROT_WRITE, _MAP_ANON|_MAP_PRIVATE, -1, 0)
	if err != 0 {
		return nil
	}
	return v
}

// QNX note (measured 2026-12-08, qnx/amd64 + qnx/arm64): posix_madvise
// (POSIX_MADV_DONTNEED) returns success but the kernel does not return
// pages: after GC + FreeOSMemory of a 256MB heap, MemStats.HeapReleased
// reached 262MB while RSS (as_stats.rss in /proc/self/vmstat) stayed
// flat at ~305MB until process exit. The madvise calls are kept (they
// are cheap and correct per POSIX advice semantics), but HeapReleased
// is misleading on QNX: the heap effectively never shrinks in RSS.
func sysUnusedOS(v unsafe.Pointer, n uintptr) {
	if debug.madvdontneed != 0 {
		madvise(v, n, _MADV_DONTNEED)
	} else {
		madvise(v, n, _MADV_FREE)
	}
}

func sysUsedOS(v unsafe.Pointer, n uintptr) {
}

func sysHugePageOS(v unsafe.Pointer, n uintptr) {
}

func sysNoHugePageOS(v unsafe.Pointer, n uintptr) {
}

func sysHugePageCollapseOS(v unsafe.Pointer, n uintptr) {
}

// Don't split the stack as this function may be invoked without a valid G,
// which prevents us from allocating more stack.
//
//go:nosplit
func sysFreeOS(v unsafe.Pointer, n uintptr) {
	munmap(v, n)
}

func sysFaultOS(v unsafe.Pointer, n uintptr) {
	mmap(v, n, _PROT_NONE, _MAP_ANON|_MAP_PRIVATE|_MAP_FIXED, -1, 0)
}

// Indicates not to reserve swap space for the mapping.
const _sunosMAP_NORESERVE = 0x40

// QNX heap-model facts (measured on QNX SDP 8.0; internal items D2/D5,
// see also the exhaustion disclosure above sysMapOS):
//
//   - mmap(2) ignores the addr hint for non-fixed mappings: the kernel
//     grants whatever its per-address-space sequential cursor points
//     at. The arena's pre-seeded hints therefore cost an extra
//     reserve/unreserve cycle plus a wasted downward-hint probe on
//     each growth, and reservations come back wherever procnto chose.
//   - Because hints are ignored and the cursor only moves forward,
//     every MAP_FIXED mapping issued by sysMapOS lands strictly inside
//     a reservation this process obtained here. That containment
//     invariant is what makes direct MAP_FIXED use safe - and it is
//     exactly what the cursor wrap at exhaustion breaks (D2).
//   - sysUsedOS is a no-op: QNX hands out reservations PROT_NONE and
//     pages materialize on first touch once sysMapOS makes the range
//     readable, so there is nothing to (un)commit inside a reservation.
func sysReserveOS(v unsafe.Pointer, n uintptr, _ string) unsafe.Pointer {
	flags := int32(_MAP_ANON | _MAP_PRIVATE)
	if GOOS == "solaris" || GOOS == "illumos" {
		// Be explicit that we don't want to reserve swap space
		// for PROT_NONE anonymous mappings. This avoids an issue
		// wherein large mappings can cause fork to fail.
		flags |= _sunosMAP_NORESERVE
	}
	p, err := mmap(v, n, _PROT_NONE, flags, -1, 0)
	if err != 0 {
		return nil
	}
	return p
}

const _sunosEAGAIN = 11
const _ENOMEM = 12

// QNX hazard (measured on QNX SDP 8.0; internal tracking item D2): the
// QNX mmap allocation cursor for non-fixed mappings wraps back to
// 0x1000 when the address space is exhausted instead of failing with
// ENOMEM. A wrapped reservation handed out by sysReserveOS above passes
// the arena address sanity checks, and the MAP_FIXED mapping below can
// then clobber existing mappings, including text and data. Go cannot
// defend against this (QNX has no MAP_FIXED_NOREPLACE); the QNX
// platform is expected to make the cursor fail with ENOMEM at
// exhaustion. Until that lands, address-space exhaustion on QNX is a
// known memory-corruption hazard and must be disclosed when the port
// is upstreamed.
func sysMapOS(v unsafe.Pointer, n uintptr, _ string) {
	p, err := mmap(v, n, _PROT_READ|_PROT_WRITE, _MAP_ANON|_MAP_FIXED|_MAP_PRIVATE, -1, 0)
	if err == _ENOMEM || ((GOOS == "solaris" || GOOS == "illumos") && err == _sunosEAGAIN) {
		throw("runtime: out of memory")
	}
	if p != v || err != 0 {
		print("runtime: mmap(", v, ", ", n, ") returned ", p, ", ", err, "\n")
		throw("runtime: cannot map pages in arena address space")
	}
}

func needZeroAfterSysUnusedOS() bool {
	return true
}
