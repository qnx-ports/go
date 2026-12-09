// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (unix || wasip1) && !qnx

package os

// openRootAtFlags are extra flags used when opening a directory that will be
// used as the root of a Root. On most platforms an ordinary directory
// descriptor works as the dirfd argument to the *at(2) family, so none are
// needed.
const openRootAtFlags = 0
