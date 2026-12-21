// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !qnx

package net

// unixgramTestBufSize is the socket buffer size used by
// TestUnixConnSpecificMethods for its unix datagram sockets.
const unixgramTestBufSize = 2048
