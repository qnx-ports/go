// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (unix && !qnx) || windows || wasip1

package os

// On qnx a directory descriptor follows the name of its directory, and a
// Root checks before each operation that the name still leads to the
// directory it opened (root_qnx.go). Elsewhere a descriptor stays with its
// directory and there is nothing to check.

// rootOpenFlags is added to the flags of every open performed for a Root.
const rootOpenFlags = 0

type rootSys struct{}

func (*rootSys) init(sysfdType) error { return nil }

func (*rootSys) close() {}

type rootDirID struct{}

func entryDirID(sysfdType, string) (rootDirID, error) { return rootDirID{}, nil }

func (rootDirID) check(sysfdType) error { return nil }

func (*root) checkDir(sysfdType, rootDirID) error { return nil }

func (*root) enterDir(sysfdType, rootDirID, string) (rootDirID, error) {
	return rootDirID{}, nil
}
