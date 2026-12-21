// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package net

// unixgramTestBufSize is the socket buffer size used by
// TestUnixConnSpecificMethods for its unix datagram sockets.
//
// On QNX a unix datagram socket whose receive buffer is 2048 bytes cannot
// queue even a minimal datagram: the sendto fails with ENOBUFS. Measured
// directly on QNX 8 (qnx/amd64 and qnx/arm64), 4096 is the smallest
// receive buffer that reliably queues datagrams.
const unixgramTestBufSize = 4096
