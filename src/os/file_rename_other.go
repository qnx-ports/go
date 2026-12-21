// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (unix && !qnx) || wasip1

package os

// renameRefusesDot reports whether os.Rename must itself reject a name
// whose last component is "." or "..". Other systems reject such a rename
// in the kernel, so there is nothing for us to check.
const renameRefusesDot = false

// dotNameError is the error rename returns for a dot-terminal name.
func dotNameError() error { return nil }
