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

package runtime

// The QNX libc call trampolines in the *_qnx*.s files refer to symbols
// named libc_foo. QNX 8.0's libc exports plain POSIX names, so map each
// trampoline symbol to the real dynamic symbol via cgo_import_dynamic,
// the same mechanism used by the OpenBSD port.

//go:cgo_import_dynamic libc_closefd close "libc.so.6"
//go:cgo_import_dynamic libc_clock_gettime clock_gettime "libc.so.6"
//go:cgo_import_dynamic libc_errno __get_errno_ptr "libc.so.6"
//go:cgo_import_dynamic libc_exit _exit "libc.so.6"
//go:cgo_import_dynamic libc_fcntl fcntl "libc.so.6"
//go:cgo_import_dynamic libc_getpid getpid "libc.so.6"
//go:cgo_import_dynamic libc_getthrid gettid "libc.so.6"
//go:cgo_import_dynamic libc_kill kill "libc.so.6"
//go:cgo_import_dynamic libc_mmap mmap "libc.so.6"
//go:cgo_import_dynamic libc_munmap munmap "libc.so.6"
//go:cgo_import_dynamic libc_open open "libc.so.6"
//go:cgo_import_dynamic libc_pipe2 pipe2 "libc.so.6"
//go:cgo_import_dynamic libc_poll poll "libc.so.6"
//go:cgo_import_dynamic libc_posix_madvise posix_madvise "libc.so.6"
//go:cgo_import_dynamic libc_pthread_attr_getstacksize pthread_attr_getstacksize "libc.so.6"
//go:cgo_import_dynamic libc_pthread_attr_destroy pthread_attr_destroy "libc.so.6"
//go:cgo_import_dynamic libc_pthread_attr_init pthread_attr_init "libc.so.6"
//go:cgo_import_dynamic libc_pthread_attr_setdetachstate pthread_attr_setdetachstate "libc.so.6"
//go:cgo_import_dynamic libc_pthread_create pthread_create "libc.so.6"
//go:cgo_import_dynamic libc_pthread_exit pthread_exit "libc.so.6"
//go:cgo_import_dynamic libc_read read "libc.so.6"
//go:cgo_import_dynamic libc_sched_yield sched_yield "libc.so.6"
//go:cgo_import_dynamic libc_sem_init sem_init "libc.so.6"
//go:cgo_import_dynamic libc_sem_post sem_post "libc.so.6"
//go:cgo_import_dynamic libc_sem_timedwait sem_timedwait "libc.so.6"
//go:cgo_import_dynamic libc_sem_wait sem_wait "libc.so.6"
//go:cgo_import_dynamic libc_setitimer setitimer "libc.so.6"
//go:cgo_import_dynamic libc_sigaction sigaction "libc.so.6"
//go:cgo_import_dynamic libc_sigaltstack sigaltstack "libc.so.6"
//go:cgo_import_dynamic libc_sigprocmask sigprocmask "libc.so.6"
//go:cgo_import_dynamic libc_sysconf sysconf "libc.so.6"
//go:cgo_import_dynamic libc_timer_create timer_create "libc.so.6"
//go:cgo_import_dynamic libc_timer_delete timer_delete "libc.so.6"
//go:cgo_import_dynamic libc_timer_settime timer_settime "libc.so.6"
//go:cgo_import_dynamic libc_thrkill pthread_kill "libc.so.6"
//go:cgo_import_dynamic libc_usleep usleep "libc.so.6"
//go:cgo_import_dynamic libc_write write "libc.so.6"
