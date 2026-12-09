// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package os

import "syscall"

// openRootAtFlags are extra flags used when opening a directory that will be
// used as the root of a Root (as the dirfd argument to the *at(2) family).
//
// On QNX Neutrino a descriptor can only be used as the dirfd argument to the
// *at(2) family if it was opened with O_DIRECTORY, so we request it here.
// newRoot still validates that the target is a directory.
const openRootAtFlags = syscall.O_DIRECTORY
