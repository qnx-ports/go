// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package routebsd

import (
	"syscall"
	"unsafe"
)

// MTU returns the interface MTU.
func (m *InterfaceMessage) MTU() int {
	return int(nativeEndian.Uint32(m.raw[m.extOff+8 : m.extOff+12]))
}

// QNX's network stack derives from FreeBSD's, and its routing-socket
// messages (fetched via sysctl CTL_NET/AF_ROUTE) use the classic BSD
// layouts: every header carries addrs, flags and index at byte offsets
// 4, 8 and 12, and the message sockaddrs begin immediately after the
// fixed-size header, 8-byte (word-size) aligned:
//
//	if_msghdr   = 168 bytes (16-byte header + 152-byte if_data,
//	                         ifi_mtu at offset 8 within if_data)
//	ifa_msghdr  = 20 bytes  (16-byte header + 4-byte metric)
//	ifma_msghdr = 16 bytes
//
// The NET_RT_IFMALIST dump reports group memberships as RTM_NEWMADDR
// messages (<net/route.h>: "#define RTM_NEWMADDR 0xf").
const (
	sizeofIfMsghdr   = 168
	sizeofIfaMsghdr  = 20
	sizeofIfmaMsghdr = 16
)

func probeRoutingStack() (int, map[int]*wireFormat) {
	var p uintptr
	align := int(unsafe.Sizeof(p))
	ifm := &wireFormat{extOff: 16, bodyOff: sizeofIfMsghdr}
	ifm.parse = ifm.parseInterfaceMessage
	ifam := &wireFormat{extOff: sizeofIfaMsghdr, bodyOff: sizeofIfaMsghdr}
	ifam.parse = ifam.parseInterfaceAddrMessage
	ifmam := &wireFormat{extOff: sizeofIfmaMsghdr, bodyOff: sizeofIfmaMsghdr}
	ifmam.parse = ifmam.parseInterfaceMulticastAddrMessage
	return align, map[int]*wireFormat{
		syscall.RTM_NEWADDR:  ifam,
		syscall.RTM_DELADDR:  ifam,
		syscall.RTM_IFINFO:   ifm,
		syscall.RTM_NEWMADDR: ifmam,
	}
}
