//go:build qnx

/*
 * $QNXLicenseC:
 * Copyright 2025, QNX Software Systems. All Rights Reserved.
 *
 * You must obtain a written license from and pay applicable license fees to QNX
 * Software Systems before you may reproduce, modify or distribute this software,
 * or any work that includes all or part of this software.   Free development
 * licenses are available for evaluation and non-commercial purposes.  For more
 * information visit http://licensing.qnx.com or email licensing@qnx.com.
 *
 * This file may contain contributions from others.  Please review this entire
 * file for other proprietary rights or license notices, as well as the QNX
 * Development Suite License Guide at http://licensing.qnx.com/license-guide/
 * for other information.
 * $
 */

// It is compiled as Go code but also used as input to mksyscall which
// parses the //sys lines and generates system call stubs.

package syscall

import (
	"internal/abi"
	"internal/byteorder"
	"sync"
	"unsafe"
)

const PTRACE_TRACEME = 0

// The socket calls imported by this package (accept4, getsockopt, sendmsg,
// and friends) live in libsocket.so.4, not in libc. Internal linking picks
// that up from the library attached to each import directive; external
// linking (forced for example by -buildmode=pie) leaves those symbols
// undefined for the host linker, and the C driver does not link libsocket
// by default on QNX. Add the flag the host linker needs.
//
//go:cgo_ldflag "-lsocket"

func direntReclen(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Reclen), unsafe.Sizeof(Dirent{}.Reclen))
}

func direntIno(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Ino), unsafe.Sizeof(Dirent{}.Ino))
}

func direntNamlen(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Namelen), unsafe.Sizeof(Dirent{}.Namelen))
}

func Syscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)
func Syscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
func RawSyscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)
func RawSyscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)

func syscallInternal(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

func syscall6Internal(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

func rawSyscallInternal(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

func rawSyscall6Internal(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

var dupTrampoline = abi.FuncPCABI0(libc_dup2_trampoline)

// Implemented in the runtime package (runtime/sys_qnx.go)
func syscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)
func syscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
func syscall6X(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
func syscallX(fn, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)
func rawSyscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)
func rawSyscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
func rawSyscall6X(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
func rawSyscallX(fn, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)

//sys ChannelCreate(__flags uint32) (err error)
//sys ChannelCreatePulsePool(__flags uint32, __config *NtoChannelConfig) (err error)
//sys ChannelDestroy(__chid int32) (err error)

//LibC Functions
//sys	access(path string, mode uint32) (err error)
//sys	chdir(path string) (err error)
//sys	chmod(path string, mode uint32) (err error)
//sys	chown(path string, uid int, gid int) (err error)
//sys	chroot(path *byte) (err error)
//sys	close(fd int) (err error)
//sys	closedir(dir uintptr) (err error)
//sys	Confstr(name int, buf []byte) (n int, err error)
//sys	Dup(fd int) (nfd int, err error)
//sysnb dup2(from int, to int) (err error)
//sysnb	execve(path *byte, argv **byte, envp **byte) (err error)
//sysnb exit() (status int)
//sys	faccessat(dirfd int, path string, mode uint32, flags int) (err error)
//sys	Fchdir(fd int) (err error)
//sys	Fchmod(fd int, mode uint32) (err error)
//sys	Fchown(fd int, uid int, gid int) (err error)
//sys	fdopendir(fd int) (dir uintptr, err error)
//sys	Flock(fd int, how int) (err error)
//sysnb	fork() (pid int, err error)
//sys	fstat(fd int, stat *Stat_t) (err error)
//sys	fstatat(dirfd int, path string, stat *Stat_t, flags int) (err error)
//sys	Fsync(fd int) (err error)
//sys	Ftruncate(fd int, length int64) (err error)
//sys	getcwd(buf []byte) (n int, err error)
// getdents is not provided by QNX libc (no getdents(2) equivalent is
// exported); Getdirentries is implemented without it. See TODO below.
//sysnb Getegid() (gid int)
//sysnb Geteuid() (uid int)
//sysnb Getgid() (gid int)
//sysnb Getpid() (pid int)
//sysnb Umask(mask int) (oldmask int)
//sysnb Getppid() (pid int)
//sysnb	Getrlimit(which int, lim *Rlimit) (err error)
//sys	Getrusage(who int, rusage *Rusage) (err error)
//sysnb Getuid() (uid int)
//sys	Kill(pid int, signum Signal) (err error)
//sys	lchown(path string, uid int, gid int) (err error)
//sys	link(path string, link string) (err error)
//sys	lstat(path string, stat *Stat_t) (err error)
//sys	mkdir(path string, mode uint32) (err error)
//sys	mkdirat(dirfd int, path string, mode uint32) (err error)
//sys	mmap(addr uintptr, length uintptr, prot int, flags int, fd int, offset int64) (xaddr uintptr, err error)
//sys	munmap(addr uintptr, length uintptr) (err error)
//sys	open(path string, mode int, perm uint32) (fd int, err error)
//sys	pread(fd int, p []byte, offset int64) (n int, err error)
//sys	pwrite(fd int, p []byte, offset int64) (n int, err error)
//sys	msync(b []byte, flags int) (err error)

// libc_ptrace_trampoline has no implementation on QNX (there is no ptrace(2)).
// The declaration exists only so the dead branch in exec_libc2.go
// (guarded by runtime.GOOS == "qnx") still type-checks; the linker drops
// it as unreachable, so no libc import is emitted for it.
func libc_ptrace_trampoline()

//sys	openat(dirfd int, path string, flags int, mode uint32) (fd int, err error)
//sys	unlinkat(dirfd int, path string, flags int) (err error)
//sys	read(fd int, p []byte) (n int, err error)
//sys	readlen(fd int, buf *byte, nbuf int) (n int, err error) = SYS_read
//sys	_readdir_r(dir uintptr, entry *byte, result **byte, bufsize uint32) (res Errno)
//sys	readlink(path string, buf []byte) (n int, err error)
//sys	readlinkat(dirfd int, path string, buf []byte) (n int, err error)
//sys	rename(from string, to string) (err error)
//sys	rmdir(path string) (err error)
//sys	lseek(fd int, offset int64, whence int) (newoffset int64, err error) = SYS_lseek
//sys	setgid(gid uintptr) (err error)
//sysnb setpgid(pid int, pgid int) (err error)
//sysnb	setrlimit(which int, lim *Rlimit) (err error)
//sysnb setsid() (err error)
//sys	setuid(uid uintptr) (err error)
//sys	stat(path string, stat *Stat_t) (err error)
//sys	symlink(path string, link string) (err error)
//sys	truncate(path string, length int64) (err error)
//sys	unlink(path string) (err error)
//sys	utimensat_libc(dirfd int, path string, times *[2]Timespec, flag int) (err error) = SYS_utimensat
//sys	write(fd int, p []byte) (n int, err error)
//sys	writev(fd int, iovecs []Iovec) (n uintptr, err error)

// POSIX process-group, priority, time, termios and fifo wrappers. These are
// required by the shared //go:build unix syscall tests (exec_unix_test.go,
// syscall_unix_test.go, syscall_test.go) and by internal/runtime/wasitest.
// QNX libc exports all of these symbols; signatures mirror syscall_dragonfly.go.
//sysnb	Getpgid(pid int) (pgid int, err error)
//sysnb	Getpgrp() (pgrp int)
//sys	Getpriority(which int, who int) (prio int, err error)
//sysnb	Gettimeofday(tv *Timeval) (err error)
//sys	mkfifo(path string, mode uint32) (err error)
//sys	Setpriority(which int, who int, prio int) (err error)
//sysnb	Tcgetpgrp(fd int) (pgid int, err error)
//sys	Tcsetpgrp(fd int, pgid int) (err error)
//sys	Uname(name *Utsname) (err error)

//Socket functions
//sys	accept4(fd int, rsa *RawSockaddrAny, addrlen *_Socklen, flags int) (nfd int, err error)
//sys	Listen(s int, backlog int) (err error)

// kevent: QNX has no kqueue(2) and libc exports no kevent symbol. The
// exported syscall.Kevent wrapper (shared BSD code) must report failure,
// not panic, like the other unsupported stubs in this file (sendfile).
func kevent(kq int, change unsafe.Pointer, nchange int, event unsafe.Pointer, nevent int, timeout *Timespec) (n int, err error) {
	return 0, ENOSYS
}

// Seek wraps lseek(2). QNX libc returns EINTR when a signal (the runtime's
// asynchronous-preemption SIGURG or the profiling SIGPROF) is delivered to the
// thread while the libc call is in flight, and does not restart lseek the way
// Linux does, so an unguarded Seek fails sporadically (e.g. "seeking in output"
// during a native make.bash). Retry on EINTR. Hand-written and calling the
// generated lowercase lseek wrapper, so this retry survives zsyscall
// regeneration and the generated file stays free of hand edits.
func Seek(fd int, offset int64, whence int) (newoffset int64, err error) {
	for {
		newoffset, err = lseek(fd, offset, whence)
		if err != EINTR {
			return newoffset, err
		}
	}
}

// utimensat is the lowercase call the shared BSD exported wrappers
// (Utimes, UtimesNano, UtimesNanoAt — i.e. os.Chtimes on every path)
// invoke directly, so the file's EINTR restart policy (see Seek) must be
// applied here rather than at an OS-specific exported layer. The ENOSYS
// sentinel the shared code tests for a missing utimensat is passed
// through untouched; QNX libc provides utimensat, so it never fires.
func utimensat(dirfd int, path string, times *[2]Timespec, flags int) (err error) {
	for {
		err = utimensat_libc(dirfd, path, times, flags)
		if err != EINTR {
			return err
		}
	}
}

// The stat family likewise restarts on EINTR for the same reason as Seek
// (see above). These calls go through the filesystem name resolution RPC,
// which libc reports as interrupted rather than restarting when a signal
// lands mid-call; not every caller in the runtime library wraps EINTR
// (os.File.lstatat, used for every readdir entry on QNX because struct
// dirent carries no d_type, does not), so an unguarded wrapper surfaces
// sporadic "lstat: interrupted function call" errors under load and cmd/go
// mistakes the directory for a missing package. Hand-written wrappers over
// the generated lowercase calls keep zsyscall regeneration clean.
func Fstat(fd int, stat *Stat_t) (err error) {
	for {
		err = fstat(fd, stat)
		if err != EINTR {
			return err
		}
	}
}

func Lstat(path string, stat *Stat_t) (err error) {
	for {
		err = lstat(path, stat)
		if err != EINTR {
			return err
		}
	}
}

func Stat(path string, st *Stat_t) (err error) {
	for {
		err = stat(path, st)
		if err != EINTR {
			return err
		}
	}
}

func Fstatat(dirfd int, path string, stat *Stat_t, flags int) (err error) {
	for {
		err = fstatat(dirfd, path, stat, flags)
		if err != EINTR {
			return err
		}
	}
}

// The remaining path-resolving (namei) libc calls share the same EINTR
// exposure as the stat family above: each resolves the path through an RPC
// to the name service, which libc reports as interrupted rather than
// restarted when a signal lands mid-call, and QNX supports no SA_RESTART.
// Hand-written exported wrappers over the generated lowercase calls (the
// //sys directives below them are lowercase accordingly) keep zsyscall
// regeneration clean and make the restarts transparent to every caller.
// Fd-based calls (read, write, pread, pwrite, poll) are deliberately not
// wrapped here: poll.FD owns their restarts. mksyscall.pl now emits the
// same restart in every generated wrapper except its %qnxNoRestart list,
// so the loops below are redundant safeguards. utimensat needs the same
// restart policy even though its exported wrappers (Utimes, UtimesNano,
// UtimesNanoAt) live in the shared syscall_bsd.go: those call the
// lowercase utimensat directly, so the lowercase name is a hand-written
// retry wrapper and the generated libc call is renamed utimensat_libc
// through the //sys entry mapping.
//
// Rename and Link are deliberately not restarted: their effects are
// non-idempotent at the name server. If the RPC commits but the reply
// is lost to the signal, libc still reports EINTR, and a retry would
// report the completed operation to the caller as ENOENT/EEXIST (for
// rename, an atomic-swap primitive, that is a data-loss hazard).
// Whether QNX guarantees that an EINTR name RPC never committed is
// pending an answer from the QNX name team; if it does, these two can
// rejoin the restart family.
func Access(path string, mode uint32) (err error) {
	for {
		err = access(path, mode)
		if err != EINTR {
			return err
		}
	}
}

func Chdir(path string) (err error) {
	for {
		err = chdir(path)
		if err != EINTR {
			return err
		}
	}
}

func Chmod(path string, mode uint32) (err error) {
	for {
		err = chmod(path, mode)
		if err != EINTR {
			return err
		}
	}
}

func Chown(path string, uid int, gid int) (err error) {
	for {
		err = chown(path, uid, gid)
		if err != EINTR {
			return err
		}
	}
}

func Faccessat(dirfd int, path string, mode uint32, flags int) (err error) {
	for {
		err = faccessat(dirfd, path, mode, flags)
		if err != EINTR {
			return err
		}
	}
}

func Lchown(path string, uid int, gid int) (err error) {
	for {
		err = lchown(path, uid, gid)
		if err != EINTR {
			return err
		}
	}
}

func Link(path string, to string) (err error) {
	// No EINTR restart: see the family header comment.
	return link(path, to)
}

func Mkfifo(path string, mode uint32) (err error) {
	for {
		err = mkfifo(path, mode)
		if err != EINTR {
			return err
		}
	}
}

func Mkdir(path string, mode uint32) (err error) {
	for {
		err = mkdir(path, mode)
		if err != EINTR {
			return err
		}
	}
}

func Mkdirat(dirfd int, path string, mode uint32) (err error) {
	for {
		err = mkdirat(dirfd, path, mode)
		if err != EINTR {
			return err
		}
	}
}

func Openat(dirfd int, path string, flags int, mode uint32) (fd int, err error) {
	for {
		fd, err = openat(dirfd, path, flags, mode)
		if err != EINTR {
			return fd, err
		}
	}
}

func Readlink(path string, buf []byte) (n int, err error) {
	for {
		n, err = readlink(path, buf)
		if err != EINTR {
			return n, err
		}
	}
}

func Rename(from string, to string) (err error) {
	// No EINTR restart: see the family header comment.
	return rename(from, to)
}

func Rmdir(path string) (err error) {
	for {
		err = rmdir(path)
		if err != EINTR {
			return err
		}
	}
}

func Symlink(path string, link string) (err error) {
	for {
		err = symlink(path, link)
		if err != EINTR {
			return err
		}
	}
}

func Truncate(path string, length int64) (err error) {
	for {
		err = truncate(path, length)
		if err != EINTR {
			return err
		}
	}
}

func Unlink(path string) (err error) {
	for {
		err = unlink(path)
		if err != EINTR {
			return err
		}
	}
}

func Unlinkat(dirfd int, path string, flags int) (err error) {
	for {
		err = unlinkat(dirfd, path, flags)
		if err != EINTR {
			return err
		}
	}
}

func Pipe(p []int) error {
	return Pipe2(p, 0)
}

//sysnb pipe2(p *[2]_C_int, flags int) (err error)

func Pipe2(p []int, flags int) error {
	if len(p) != 2 {
		return EINVAL
	}
	var pp [2]_C_int
	err := pipe2(&pp, flags)
	if err == nil {
		p[0] = int(pp[0])
		p[1] = int(pp[1])
	}
	return err
}

// QNX libc provides no raw directory-entry syscall (no getdents(2), no
// BSD getdirentries(2)); directory reads must go through the readdir(3)
// family, which keeps its position in an opaque DIR stream. Getdirentries
// below emulates the BSD entry interface on top of fdopendir/_readdir_r,
// caching the stream per descriptor so that the repeated ReadDirent calls
// made by os.File resume where the previous call stopped. The stream is
// released at end-of-directory or when the descriptor is closed.
var (
	dirMu      sync.Mutex
	dirStreams = make(map[int]uintptr) // fd -> libc DIR*
	dirStash   = make(map[int][]byte)  // fd -> raw dirent bytes consumed from the
	// DIR stream but not yet emitted because
	// they did not fit the caller's buffer.

	// readdirEntry backs each _readdir_r call; guarded by dirMu.
	// It exceeds any possible record: d_name is capped at NAME_MAX.
	readdirEntry [4096]byte
)

// closeDirStream releases the cached DIR stream for fd, if any.
// The caller must hold dirMu.
func closeDirStream(fd int) {
	if d, ok := dirStreams[fd]; ok {
		if d != 0 { // 0 is the exhausted-stream sentinel, not a real DIR*
			closedir(d)
		}
		delete(dirStreams, fd)
	}
	// Drop any stashed entry too, so a recycled descriptor never inherits it.
	delete(dirStash, fd)
}

// Open wraps libc open(2) to give pure read-only opens of a directory the
// O_DIRECTORY flag. QNX's directory APIs (fdopendir/readdir, the *at(2)
// family, and fchdir) only operate on a directory descriptor that was opened
// with O_DIRECTORY, but callers such as os.Open and a raw
// syscall.Open(path, O_RDONLY) do not request it, because they must also work
// for regular files and for creating or writing files (and O_DIRECTORY makes
// open fail with ENOTDIR on a non-directory). For a read-only open we first
// try with O_DIRECTORY; if the path is not a directory the open returns
// ENOTDIR and we retry without it. Opens that create, truncate, append, or
// write are passed through untouched. Both branches retry EINTR, like
// the other namei wrappers above.
func Open(path string, mode int, perm uint32) (fd int, err error) {
	if mode&(O_CREAT|O_TRUNC|O_EXCL|O_WRONLY|O_RDWR|O_APPEND) == 0 && mode&O_DIRECTORY == 0 {
		for {
			fd, err = open(path, mode|O_DIRECTORY, perm)
			if err != EINTR {
				break
			}
		}
		if err == nil {
			return fd, nil
		}
		if err != ENOTDIR {
			return fd, err
		}
	}
	for {
		fd, err = open(path, mode, perm)
		if err != EINTR {
			return fd, err
		}
	}
}

// Close wraps libc close(2) so that a closed directory descriptor also
// tears down its cached DIR stream; otherwise a later reuse of the
// descriptor number as a directory would resume the stale stream.
func Close(fd int) (err error) {
	// Release the cached stream BEFORE the descriptor. If close(2) ran first,
	// the descriptor number would be immediately available for a concurrent
	// open(2) to recycle; that goroutine's SetDirStream could install a fresh
	// stream under the reused number, which this call's closeDirStream would
	// then delete out from under it, making the other reader reopen the
	// directory from the start and report every entry twice.
	dirMu.Lock()
	closeDirStream(fd)
	dirMu.Unlock()
	// QNX differs from Linux here: if close(2) is interrupted by a signal it
	// returns EINTR and LEAVES THE DESCRIPTOR OPEN (see the QNX close(2) lib
	// ref), so the caller must retry or it leaks the fd. There is no SA_RESTART
	// on QNX to do this for us, and poll.SysFile.destroy deliberately does not
	// retry because Linux closes the fd on EINTR. Retry until something other
	// than EINTR is returned.
	for {
		err = close(fd)
		if err != EINTR {
			return err
		}
	}
}

// SetDirStream associates a directory stream opened from path with fd so that
// Getdirentries(fd, ...) reads through the path-based stream instead of calling
// fdopendir(fd) directly. QNX's fdopendir(3) only succeeds when the descriptor
// was opened with O_DIRECTORY; the Open wrapper above injects O_DIRECTORY for
// plain read-only opens, but descriptors that bypass that injection (e.g.
// read-write opens of a directory) still cannot fdopendir. Reopening the path
// with O_DIRECTORY gives a valid directory handle.
// It is a no-op if a stream is already cached for fd.
func SetDirStream(fd int, path string) error {
	dirMu.Lock()
	defer dirMu.Unlock()
	if _, ok := dirStreams[fd]; ok {
		return nil
	}
	fdD, err := Open(path, O_RDONLY|O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	// path is resolved relative to the process working directory, but fd may
	// have been opened relative to a different directory: os.RemoveAll
	// recurses with openat and primes the stream with the bare entry name,
	// which can resolve to an unrelated directory (and made RemoveAll
	// enumerate and "delete" the wrong directory's entries). Associate the
	// new stream with fd only if both descriptors refer to the same object;
	// otherwise the caller falls back to fdopendir(fd), which is correct
	// whenever fd itself was opened with O_DIRECTORY.
	var st, stD Stat_t
	if err := Fstat(fd, &st); err != nil {
		close(fdD)
		return err
	}
	if err := Fstat(fdD, &stD); err != nil {
		close(fdD)
		return err
	}
	if st.Dev != stD.Dev || st.Ino != stD.Ino {
		close(fdD)
		return EINVAL
	}
	d, err := fdopendir(fdD) // fdopendir takes ownership of fdD on success
	if err != nil {
		close(fdD)
		return err
	}
	if d == 0 {
		close(fdD)
		return EBADF
	}
	dirStreams[fd] = d
	return nil
}

func Getdirentries(fd int, buf []byte, basep *uintptr) (n int, err error) {
	// Emulate getdirentries(2) via fdopendir/_readdir_r (see note above).
	// A libc DIR position cannot be expressed as a file offset on QNX,
	// so basep is ignored.
	_ = basep
	const hdrlen = 20 // offsetof(struct dirent, d_name) on this ABI
	if len(buf) < hdrlen+8 {
		return 0, EINVAL
	}

	dirMu.Lock()
	defer dirMu.Unlock()

	d, ok := dirStreams[fd]
	if ok && d == 0 {
		// End of directory already reported for this descriptor: keep
		// reporting EOF instead of reopening (which would rewind).
		return 0, nil
	}
	if !ok {
		// fdopendir(3) takes ownership of the descriptor it is handed,
		// while our caller keeps ownership of fd: give it a duplicate.
		fd2, err := Dup(fd)
		if err != nil {
			return 0, err
		}
		d, err = fdopendir(fd2)
		if err != nil {
			close(fd2)
			return 0, err
		}
		if d == 0 {
			close(fd2)
			return 0, EBADF
		}
		dirStreams[fd] = d
		delete(dirStash, fd) // fresh stream: no carried-over entry
	}

	// emit packs one raw libc dirent (e, at least hdrlen+namelen bytes,
	// namelen > 0) into the front of buf as a Go Dirent and advances buf.
	// It reports the output record length and whether it fit.
	emit := func(e []byte, namelen int) (reclen int, ok bool) {
		// QNX convention: reclen covers the header plus the NUL-terminated
		// name, rounded up to the entry alignment (dirent_calc_reclen).
		reclen = (hdrlen + namelen + 1 + 7) & ^7
		if reclen > len(buf) {
			return reclen, false
		}
		byteorder.LEPutUint64(buf[0:], byteorder.LEUint64(e[0:]))
		byteorder.LEPutUint64(buf[8:], byteorder.LEUint64(e[8:]))
		byteorder.LEPutUint16(buf[16:], uint16(reclen))
		byteorder.LEPutUint16(buf[18:], uint16(namelen))
		copy(buf[hdrlen:], e[hdrlen:hdrlen+namelen])
		for i := hdrlen + namelen; i < reclen; i++ {
			buf[i] = 0
		}
		buf = buf[reclen:]
		return reclen, true
	}

	for {
		// If a previous call could not fit a consumed entry in the caller's
		// buffer, it stashed it here. Emit that first: _readdir_r already
		// advanced past it, so it must not be read again or it would be lost.
		if st := dirStash[fd]; st != nil {
			namelen := int(byteorder.LEUint16(st[18:]))
			reclen, ok := emit(st, namelen)
			if !ok {
				if n == 0 {
					return 0, ERANGE
				}
				break // still no room; keep stashing it for the next call
			}
			delete(dirStash, fd)
			n += reclen
			continue
		}

		var result *byte
		if e := _readdir_r(d, &readdirEntry[0], &result, uint32(len(readdirEntry))); e != 0 {
			if e == EINTR {
				// Interrupted before an entry was delivered; the DIR stream
				// is unchanged, so retry rather than handing back a partial
				// listing with EINTR (which callers mistake for an empty or
				// missing package directory). QNX has no SA_RESTART.
				continue
			}
			return n, e
		}
		if result == nil {
			// End of directory: release the stream and record the exhausted
			// sentinel so a later refill returns EOF (0 bytes) rather than
			// reopening the directory from the beginning and looping forever.
			closedir(d)
			dirStreams[fd] = 0
			break
		}
		e := readdirEntry[:]
		ino := byteorder.LEUint64(e[0:])
		namelen := int(byteorder.LEUint16(e[18:]))
		if ino == 0 || namelen <= 0 || hdrlen+namelen >= len(e) {
			// Hole or corrupt record: drop it, like BSD does for
			// zero-inode entries.
			continue
		}
		reclen, ok := emit(e, namelen)
		if !ok {
			if n == 0 {
				return 0, ERANGE
			}
			// The entry has already been consumed from the DIR stream; stash
			// a copy so the next call emits it instead of dropping it.
			dirStash[fd] = append([]byte(nil), e[:hdrlen+namelen]...)
			break // resume at this entry on the next call
		}
		n += reclen
	}
	return n, nil
}

//sys	sysctl(mib []_C_int, old *byte, oldlen *uintptr, new *byte, newlen uintptr) (err error)

// nametomib: QNX 8 has no sysctl facility; libc provides neither sysctl(3)
// nor sysctlnametomib(3) (verified with nm on target). Every exported
// Sysctl/SysctlRaw/SysctlUint32 entry point (shared BSD code) consults
// nametomib first, so the whole family reports ENOSYS here instead of
// passing a nil mib buffer through to a nonexistent libc symbol. The
// lowercase sysctl wrapper remains only because the shared bodies
// reference it; it is unreachable.
func nametomib(name string) (mib []_C_int, err error) {
	return nil, ENOSYS
}

func sendfile(outfd int, infd int, offset *int64, count int) (written int, err error) {
	return -1, ENOSYS
}

func Accept4(fd int, flags int) (nfd int, sa Sockaddr, err error) {
	var rsa RawSockaddrAny
	var len _Socklen = SizeofSockaddrAny
	nfd, err = accept4(fd, &rsa, &len, flags)
	if err != nil {
		return
	}
	if len > SizeofSockaddrAny {
		panic("RawSockaddrAny too small")
	}
	sa, err = anyToSockaddr(&rsa)
	if err != nil {
		Close(nfd)
		nfd = 0
	}
	return
}

// Exported typical syscalls that other packages expect
var (
	SYS_EXECVE     = abi.FuncPCABI0(libc_execve_trampoline)
	SYS_FSTATAT    = abi.FuncPCABI0(libc_fstatat_trampoline)
	SYS_MKDIRAT    = abi.FuncPCABI0(libc_mkdirat_trampoline)
	SYS_OPENAT     = abi.FuncPCABI0(libc_openat_trampoline)
	SYS_READLINKAT = abi.FuncPCABI0(libc_readlinkat_trampoline)
	SYS_UNLINKAT   = abi.FuncPCABI0(libc_unlinkat_trampoline)
)

// execveRetryEINTR wraps libc execve with an EINTR retry.
//
// On the microkernel, exec is an RPC to procnto, and a signal landing
// mid-call (async-preempt SIGURG storms are enough: 30/30 in-process
// syscall.Exec chains failed with EINTR on QNX SDP 8.0 under 100 busy
// goroutines plus CPU load, while the fork+exec path never failed
// because forkAndExecInChild runs with signals blocked) makes libc
// return EINTR. Retrying is safe by construction: if this call is
// returning to us at all, the new image has not taken over, so the
// exec did not commit. A QNX-side written guarantee that EINTR execve
// is always pre-commit is requested on the kernel-team list (same
// family as D1's rename/link question).
func execveRetryEINTR(path *byte, argv **byte, envp **byte) error {
	for {
		err := execve(path, argv, envp)
		if err != EINTR {
			return err
		}
	}
}

func init() {
	// exec_unix.go routes qnx through the libc execve path (its
	// execveLibc switch lists qnx because RawSyscall must not be used
	// here); wire it to the EINTR-retrying libc wrapper, like
	// syscall_darwin.go and syscall_openbsd.go do for their platforms.
	// Without this, syscall.Exec and every os/exec spawn
	// nil-dereferences.
	execveLibc = execveRetryEINTR
}
