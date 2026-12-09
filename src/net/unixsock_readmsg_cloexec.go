// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// QNX: MSG_CMSG_CLOEXEC is accepted but silently ineffective on QNX
// SDP 8.0 (measured on both architectures: TestUnixConnReadMsgUnixSCMRightsCloseOnExec
// gets received fds back with fd flags 0x0), so qnx must
// take the manual close-on-exec fallback here rather than rely on the
// kernel flag (triage item D4).

//go:build aix || darwin || freebsd || qnx || solaris

package net

import "syscall"

const readMsgFlags = 0

func setReadMsgCloseOnExec(oob []byte) {
	scms, err := syscall.ParseSocketControlMessage(oob)
	if err != nil {
		return
	}

	for _, scm := range scms {
		if scm.Header.Level == syscall.SOL_SOCKET && scm.Header.Type == syscall.SCM_RIGHTS {
			fds, err := syscall.ParseUnixRights(&scm)
			if err != nil {
				continue
			}
			for _, fd := range fds {
				syscall.CloseOnExec(fd)
			}
		}
	}
}
