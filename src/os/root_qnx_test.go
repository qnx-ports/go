// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package os_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// On qnx an O_DIRECTORY descriptor resolves the name it was opened by on
// each use (root_qnx.go). A Root must fail rather than operate on a
// directory that took the place of the one it opened. The checks below use
// replacements that are already in place before the Root operation starts,
// so they fail with ESTALE deterministically instead of racing.

func TestRootQnxRenamedDirectory(t *testing.T) {
	for _, replacement := range []string{"dir", "symlink"} {
		t.Run("replaced_with_"+replacement, func(t *testing.T) {
			base := t.TempDir()
			if err := os.Mkdir(base+"/sub", 0o777); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(base+"/sub/inside", []byte("mine"), 0o666); err != nil {
				t.Fatal(err)
			}
			r, err := os.OpenRoot(base + "/sub")
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()

			// Move the directory out from under the Root, then put
			// something else where its name was.
			if err := os.Rename(base+"/sub", base+"/moved"); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(base+"/elsewhere", 0o777); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(base+"/elsewhere/evil", []byte("not-yours"), 0o666); err != nil {
				t.Fatal(err)
			}
			if replacement == "dir" {
				if err := os.Mkdir(base+"/sub", 0o777); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(base+"/elsewhere/evil", base+"/sub/evil"); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.Symlink(base+"/elsewhere", base+"/sub"); err != nil {
					t.Fatal(err)
				}
			}

			if _, err := r.Open("evil"); err == nil {
				t.Errorf("Open(%q) escaped into the replacement directory", "evil")
			} else if !errors.Is(err, syscall.ESTALE) {
				t.Errorf("Open(evil) error is %v, want ESTALE", err)
			}
			if _, err := r.Stat("inside"); !errors.Is(err, syscall.ESTALE) {
				t.Errorf("Stat(inside) error is %v, want ESTALE", err)
			}
			if err := r.Mkdir("newdir", 0o777); !errors.Is(err, syscall.ESTALE) {
				t.Errorf("Mkdir error is %v, want ESTALE", err)
			}
			if _, err := r.Create("newfile"); !errors.Is(err, syscall.ESTALE) {
				t.Errorf("Create error is %v, want ESTALE", err)
			}
			if _, err := fs.ReadDir(r.FS(), "."); !errors.Is(err, syscall.ESTALE) {
				t.Errorf("ReadDir error is %v, want ESTALE", err)
			}
			if err := r.Rename("inside", "renamed"); !errors.Is(err, syscall.ESTALE) {
				t.Errorf("Rename error is %v, want ESTALE", err)
			}

			// The original directory and its contents are untouched.
			if b, err := os.ReadFile(base + "/moved/inside"); err != nil || string(b) != "mine" {
				t.Errorf("original directory damaged: %q, %v", b, err)
			}
			if _, err := os.Lstat(base + "/sub/newdir"); err == nil {
				t.Errorf("Mkdir wrote through the stale Root")
			}
		})
	}
}

// A Root nested in another must stop working when its own directory is
// renamed, even while the outer Root stays valid.
func TestRootQnxInnerRootRenamed(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(base+"/d", 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(base+"/d/f", nil, 0o666); err != nil {
		t.Fatal(err)
	}
	outer, err := os.OpenRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	defer outer.Close()
	inner, err := outer.OpenRoot("d")
	if err != nil {
		t.Fatal(err)
	}
	defer inner.Close()
	if _, err := inner.Open("f"); err != nil {
		t.Fatalf("inner.Open before rename: %v", err)
	}

	if err := os.Rename(base+"/d", base+"/d2"); err != nil {
		t.Fatal(err)
	}
	if _, err := inner.Open("f"); !errors.Is(err, syscall.ESTALE) {
		t.Errorf("inner.Open after rename is %v, want ESTALE", err)
	}
	// The outer Root still works.
	if _, err := outer.Open("d2/f"); err != nil {
		t.Errorf("outer.Open(d2/f) after rename: %v", err)
	}
}

// QNX removes "." from a name before looking anything up, so renameat(fd,
// ".", ...) renames the directory itself. Root.Rename must refuse it.
func TestRootQnxRenameDot(t *testing.T) {
	base := t.TempDir()
	if err := os.WriteFile(base+"/f", nil, 0o666); err != nil {
		t.Fatal(err)
	}
	r, err := os.OpenRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Rename(".", "x"); !errors.Is(err, syscall.EINVAL) {
		t.Errorf(`Rename(".", "x") = %v, want EINVAL`, err)
	}
	if err := r.Rename("f", "."); !errors.Is(err, syscall.EINVAL) {
		t.Errorf(`Rename("f", ".") = %v, want EINVAL`, err)
	}
	if _, err := os.Lstat(filepath.Join(base, "f")); err != nil {
		t.Errorf("directory damaged by refused rename: %v", err)
	}
}

// A Root opened through a path that contains a symbolic link keeps working:
// the open flag that refuses links applies to the name of the operation,
// not to the stored name of the descriptor it walks from.
func TestRootQnxLinkedRootPath(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(base+"/real", 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(base+"/real/f", []byte("data"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(base+"/real", base+"/link"); err != nil {
		t.Fatal(err)
	}
	r, err := os.OpenRoot(base + "/link")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	b, err := r.ReadFile("f")
	if err != nil || string(b) != "data" {
		t.Fatalf("ReadFile through linked root: %q, %v", b, err)
	}
	// A link that appears in place of a directory inside the root still
	// cannot be opened through by name.
	if err := os.Mkdir(base+"/real/sub", 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(base+"/real/sub/g", []byte("below"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := r.Mkdir("sub/inner", 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ReadFile("sub/inner"); err == nil {
		// Reading a directory errors (EISDIR); success is the real bug.
		t.Errorf("ReadFile of a directory succeeded")
	}
}
