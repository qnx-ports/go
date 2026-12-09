// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build ignore

/*
Input to cgo -godefs.  See also mkerrors.sh and mkall.sh

The QNX syscall ABI is identical on amd64 and arm64, so the generated
ztypes_qnx_{amd64,arm64}.go are byte-identical pairs. Regenerate
through mkall.sh: its qnx mktypes pins -fsigned-char, because the QNX
aarch64 compiler defaults to unsigned char and a bare native run would
silently drift the pair (int8 vs uint8 in Name/Data/Sysname fields).
*/

// +godefs map struct_in_addr [4]byte /* in_addr */
// +godefs map struct_in6_addr [16]byte /* in6_addr */

package syscall

/*
#include <dirent.h>
#include <fcntl.h>
#include <resolv.h>
#include <stdint.h>
#include <net/if.h>
#include <net/if_dl.h>
#include <net/route.h>
#include <netinet/icmp6.h>
#include <sys/ioctl.h>
#include <sys/neutrino.h>
#include <sys/poll.h>
#include <sys/resource.h>
#include <sys/socket.h>
#include <sys/sysctl.h>
#include <sys/un.h>
#include <sys/utsname.h>

// Go does not like unions and just uses the first value.  We want to force the time to be a timespec.
#define _NEW_TS_GO2008(__field) __extension__ struct timespec __field;
struct stat_go_t {
   __STAT_FIELDS(64, GO, 2008)
};

enum {
   sizeofPtr = sizeof(void *),
   enumTIOCSPGRP = (unsigned)TIOCSPGRP,
   enumTIOCNOTTY = (unsigned)TIOCNOTTY,
   enumTIOCSCTTY = (unsigned)TIOCSCTTY,
};

union sockaddr_all {
   struct sockaddr s1;
   struct sockaddr_in s2;
   struct sockaddr_in6 s3;
   struct sockaddr_un s4;
   struct sockaddr_dl s5;
};

struct sockaddr_any {
   struct sockaddr addr;
   char pad[sizeof(union sockaddr_all) - sizeof(struct sockaddr)];
};

*/
import "C"

type (
	_C_short     C.short
	_C_int       C.int
	_C_long      C.long
	_C_long_long C.longlong
)

const (
	sizeofPtr = C.sizeofPtr

	SizeofCmsghdr          = C.sizeof_struct_cmsghdr
	SizeofRtMsghdr         = C.sizeof_struct_rt_msghdr
	SizeofSockaddrInet4    = C.sizeof_struct_sockaddr_in
	SizeofSockaddrInet6    = C.sizeof_struct_sockaddr_in6
	SizeofSockaddrDatalink = C.sizeof_struct_sockaddr_dl
	SizeofSockaddrAny      = C.sizeof_struct_sockaddr_any
	SizeofSockaddrUnix     = C.sizeof_struct_sockaddr_un
	SizeofSockaddrStorage  = C.sizeof_struct_sockaddr_storage
	SizeofIPMreq           = C.sizeof_struct_ip_mreq
	SizeofIPv6Mreq         = C.sizeof_struct_ipv6_mreq
	SizeofIPv6MTUInfo      = C.sizeof_struct_ip6_mtuinfo
	SizeofICMPv6Filter     = C.sizeof_struct_icmp6_filter
	SizeofLinger           = C.sizeof_struct_linger

	pathMax = C.PATH_MAX

	TIOCSPGRP = C.enumTIOCSPGRP
	TIOCNOTTY = C.enumTIOCNOTTY
	TIOCSCTTY = C.enumTIOCSCTTY

	_AT_FDCWD = C.AT_FDCWD

	CS_HOSTNAME = C._CS_HOSTNAME

	RTM_ADD        = C.RTM_ADD
	RTM_DELETE     = C.RTM_DELETE
	RTM_CHANGE     = C.RTM_CHANGE
	RTM_GET        = C.RTM_GET
	RTM_LOSING     = C.RTM_LOSING
	RTM_REDIRECT   = C.RTM_REDIRECT
	RTM_MISS       = C.RTM_MISS
	RTM_LOCK       = C.RTM_LOCK
	RTM_RESOLVE    = C.RTM_RESOLVE
	RTM_NEWADDR    = C.RTM_NEWADDR
	RTM_DELADDR    = C.RTM_DELADDR
	RTM_IFINFO     = C.RTM_IFINFO
	RTM_NEWMADDR   = C.RTM_NEWMADDR
	RTM_IFANNOUNCE = C.RTM_IFANNOUNCE
	RTM_VERSION    = C.RTM_VERSION

	RTAX_NETMASK = C.RTAX_NETMASK
	RTAX_BRD     = C.RTAX_BRD
	RTAX_IFP     = C.RTAX_IFP
	RTAX_IFA     = C.RTAX_IFA
	RTAX_MAX     = C.RTAX_MAX

	RTA_DST     = C.RTA_DST
	RTA_GATEWAY = C.RTA_GATEWAY
	RTA_NETMASK = C.RTA_NETMASK
	RTA_GENMASK = C.RTA_GENMASK
	RTA_IFP     = C.RTA_IFP
	RTA_IFA     = C.RTA_IFA
	RTA_AUTHOR  = C.RTA_AUTHOR
	RTA_BRD     = C.RTA_BRD

	IFF_UP          = C.IFF_UP
	IFF_BROADCAST   = C.IFF_BROADCAST
	IFF_RUNNING     = C.IFF_RUNNING
	IFF_LOOPBACK    = C.IFF_LOOPBACK
	IFF_POINTOPOINT = C.IFF_POINTOPOINT
	IFF_MULTICAST   = C.IFF_MULTICAST

	CTL_NET = C.CTL_NET
)

// For kernel calls
type NtoChannelConfig C.struct_nto_channel_config
type MsgInfo C.struct__msg_info64
type CredInfo C.struct__cred_info
type ClientInfo C.struct__client_info
type ClientAble C.struct__client_able
type Iovec C.struct_iovec

// Needed for Go
type sigset C.sigset_t
type Rlimit C.struct_rlimit
type Rusage C.struct_rusage
type sigevent C.struct_sigevent
type Timespec C.struct_timespec
type Timeval C.struct_timeval
type Cmsghdr C.struct_cmsghdr
type _Socklen C.socklen_t
type _Gid_t C.gid_t
type Sigset_t C._Uint64t
type Utsname C.struct_utsname

// Filesystems
type Dirent C.struct_dirent
type Stat_t C.struct_stat_go_t
type Flock_t C.struct_flock
type PollFd C.struct_pollfd
type FdSet C.struct_fd_set

// Networking
type RawSockaddr C.struct_sockaddr
type RawSockaddrInet4 C.struct_sockaddr_in
type RawSockaddrInet6 C.struct_sockaddr_in6
type RawSockaddrUnix C.struct_sockaddr_un
type RawSockaddrDatalink C.struct_sockaddr_dl
type RawSockaddrAny C.struct_sockaddr_any
type IPMreq C.struct_ip_mreq
type IPv6Mreq C.struct_ipv6_mreq
type Linger C.struct_linger
type ICMPv6Filter C.struct_icmp6_filter
type IPv6MTUInfo C.struct_ip6_mtuinfo
type Msghdr C.struct_msghdr
type RtMsghdr C.struct_rt_msghdr
type IfMsghdr C.struct_if_msghdr
type IfaMsghdr C.struct_ifa_msghdr
type RtMetrics C.struct_rt_metrics
type IfData C.struct_if_data
type IfAnnounceMsghdr C.struct_if_announcemsghdr

type SockaddrDatalink struct {
	Len    uint8
	Family uint8
	Index  uint16
	Type   uint8
	Nlen   uint8
	Alen   uint8
	Slen   uint8
	Data   [46]int8
	raw    RawSockaddrDatalink
}

type Kevent_t struct{}

type Statfs_t struct{}
