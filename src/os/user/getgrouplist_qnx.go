// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !osusergo && cgo && qnx

package user

import (
	"internal/syscall/unix"
)

// getGroupList wraps unix.Getgrouplist for QNX.
//
// Unlike Darwin, QNX getgrouplist(3) does not set *n to the required size
// when it returns -1; it leaves *n unchanged (verified on real hardware).
// The caller (listGroups in cgo_listgroups_unix.go) treats rv == -1 as
// "retry once with *n as the required size", so on failure force *n to the
// caller's limit (maxGroups) and let the single retry do the work. Users
// belonging to more than maxGroups groups end up with an explicit error
// from the caller instead of a silently truncated group list.
func getGroupList(name *_C_char, userGID _C_gid_t, gids *_C_gid_t, n *_C_int) _C_int {
	err := unix.Getgrouplist(name, userGID, gids, n)
	if err == nil {
		return 0
	}
	if int(*n) < maxGroups {
		*n = _C_int(maxGroups)
	}
	return -1
}
