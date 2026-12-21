// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package os

import "syscall"

// renameRefusesDot reports whether os.Rename must itself reject a name
// whose last component is "." or "..".
//
// QNX strips "." and ".." from a name before it looks anything up, so
// rename("dir/.", "x") renames dir itself and rename(".", "x") renames the
// working directory (confirmed on QNX SDP 8.0 from native C). POSIX instead
// says such a rename fails with EINVAL. To match POSIX, and to match
// Root.Rename (root_openat.go), reject the name before reaching the system
// call.
const renameRefusesDot = true

// dotNameError is the error rename returns for a dot-terminal name.
func dotNameError() error { return syscall.EINVAL }
