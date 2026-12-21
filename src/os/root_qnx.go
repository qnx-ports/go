// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package os

import (
	"internal/syscall/unix"
	"syscall"
)

// A QNX directory descriptor opened with O_DIRECTORY (the only kind the
// *at family accepts as a dirfd) resolves the name it was opened by on
// every use, not the directory that was open when the descriptor was
// created: after that name is renamed away and a different directory
// takes its place, fstat on the descriptor reports the new directory and
// the *at calls operate on it. A Root must therefore detect that its
// descriptors have been moved out from under it before using them.
//
// A descriptor of a directory opened without O_DIRECTORY stays with the
// directory (fstat keeps reporting the original one), but the *at family
// refuses it as a dirfd. A Root keeps one such descriptor of its directory
// as an identity pin: before each operation it fstats the working
// descriptor and fails with ESTALE unless it still reports the device and
// inode number of the pin. Holding the pin open also keeps the file system
// from handing the same inode number to a new directory, so a directory
// recreated under the Root's name is detected even if it reuses the number.
//
// Directories below the Root are opened for a single operation. When one
// is opened, its device and inode number are taken from its entry in the
// parent directory without following symbolic links (fstatat with
// AT_SYMLINK_NOFOLLOW) and compared against the opened descriptor before
// it is used, and the parent's identity is rechecked first. A directory on
// the path that has become a symbolic link, or been replaced, since the
// walk opened it makes the operation fail with ESTALE.
//
// The checks and the operation that follows them are separate system
// calls, so a name that changes in between is not seen. The calls that
// open files (Open, Create, OpenFile, OpenRoot, and what builds on them)
// close that gap for symbolic links with O_NOSYMLINK, which fails the open
// if any element of the name is a symbolic link (the directory
// descriptor's own stored name is not part of that name, so a Root opened
// through a link keeps working). The operations that take no open flag
// (Mkdir, Remove, Rename, Link, Symlink, Readlink, Stat, Lstat, Chmod,
// Chown, Chtimes) rely on the checks alone.
//
// RemoveAll (with or without a Root) rechecks each directory it enters
// against its parent's entry before deleting a batch of names
// (removeall_at.go).

// openRootAtFlags are extra flags used when opening a directory that will be
// used as the root of a Root (as the dirfd argument to the *at(2) family).
//
// On QNX Neutrino a descriptor can only be used as the dirfd argument to the
// *at(2) family if it was opened with O_DIRECTORY, so we request it here.
// newRoot still validates that the target is a directory.
const openRootAtFlags = syscall.O_DIRECTORY

// rootOpenFlags is added to the flags of every open performed for a Root.
// The walk resolves one path element at a time and reads symbolic links
// itself, so the system only meets a link where one appeared after the
// walk passed it, or in the last element, where O_NOFOLLOW already gives a
// matching error.
const rootOpenFlags = syscall.O_NOSYMLINK

// rootSys is the part of a root that only qnx has.
type rootSys struct {
	handle int       // the directory, opened without O_DIRECTORY
	id     rootDirID // what fstat reports for handle
	ok     bool      // handle is open
}

// rootDirID is the device and inode number of a directory.
type rootDirID struct {
	dev, ino uint64
}

// rootDirIDOf returns what fstat reports for fd.
func rootDirIDOf(fd int) (rootDirID, error) {
	var st syscall.Stat_t
	if err := ignoringEINTR(func() error { return syscall.Fstat(fd, &st) }); err != nil {
		return rootDirID{}, err
	}
	return rootDirID{uint64(st.Dev), uint64(st.Ino)}, nil
}

// check returns ESTALE if fd does not lead to the directory id. A failed
// fstat means the name the descriptor follows no longer resolves at all,
// which is the same condition reported in the vocabulary of a stale file
// handle.
func (id rootDirID) check(fd int) error {
	now, err := rootDirIDOf(fd)
	if err != nil {
		return syscall.ESTALE
	}
	if now != id {
		return syscall.ESTALE
	}
	return nil
}

// init opens the pin descriptor for the directory of fd. Reopening fd
// through "." (which QNX removes from the name before looking it up)
// yields a descriptor of the directory fd leads to now, opened without
// O_DIRECTORY so it stays with that directory. O_NOSYMLINK refuses the
// open if a link has taken the place of any part of the path in the
// meantime, so a pin is never one of a directory that a link substituted.
func (s *rootSys) init(fd int) error {
	var h int
	err := ignoringEINTR(func() error {
		var err error
		h, err = unix.Openat(fd, ".", syscall.O_RDONLY|syscall.O_CLOEXEC|syscall.O_NOSYMLINK, 0)
		return err
	})
	if err != nil {
		return err
	}
	id, err := rootDirIDOf(h)
	if err == nil {
		// The name may have changed between the two opens.
		err = id.check(fd)
	}
	if err != nil {
		syscall.Close(h)
		return err
	}
	s.handle, s.id, s.ok = h, id, true
	return nil
}

func (s *rootSys) close() {
	if s.ok {
		syscall.Close(s.handle)
		s.ok = false
	}
}

// checkDir is called before an operation on a name in dirfd. dirfd is the
// descriptor of the root, or of a directory below it which had id when it
// was opened. checkDir fails unless both still lead to the same directories
// they did before.
func (r *root) checkDir(dirfd int, id rootDirID) error {
	if err := r.sys.id.check(r.fd); err != nil {
		return err
	}
	if dirfd != r.fd {
		return id.check(dirfd)
	}
	return nil
}

// entryDirID returns the device and inode number of the entry name in
// parent, read without following a symbolic link. It fails with ESTALE if
// the entry is not a directory.
func entryDirID(parent int, name string) (rootDirID, error) {
	var st syscall.Stat_t
	var err error
	if e := ignoringEINTR(func() error {
		err = unix.Fstatat(parent, name, &st, unix.AT_SYMLINK_NOFOLLOW)
		return err
	}); e != nil {
		return rootDirID{}, e
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFDIR {
		return rootDirID{}, syscall.ESTALE
	}
	return rootDirID{uint64(st.Dev), uint64(st.Ino)}, nil
}

// enterDir is called after the directory name was opened in parent. It
// returns the device and inode number of that entry of parent. It fails if
// the entry is no longer a directory, or if parent no longer leads to the
// directory it led to when it was opened, because name was then looked up
// somewhere else.
func (r *root) enterDir(parent int, parentID rootDirID, name string) (rootDirID, error) {
	id, err := entryDirID(parent, name)
	if err != nil {
		return id, err
	}
	if parent == r.fd {
		parentID = r.sys.id
	}
	return id, parentID.check(parent)
}
