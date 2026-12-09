// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx && arm64

package runtime

// settls is declared for go vet so the assembly definition in
// sys3_qnx_arm64.s / sys3_qnx_amd64.s has a matching Go declaration. On QNX
// the thread register is configured by the C library at thread creation, so
// the assembly body is a no-op and nothing in the runtime actually calls it.
// The tag stays arm64-only: on amd64 (any GOOS) the declaration already
// comes from stubs_amd64.go, so widening this tag redeclares settls.
func settls()
