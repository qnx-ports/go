// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !qnx

package os

// initDirRead is a no-op on platforms whose directory reads go through
// getdirentries/getdents directly (QNX overrides this in dir_qnx.go).
func (f *File) initDirRead() {}
