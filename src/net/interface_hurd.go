// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"internal/syscall/unix"
	"syscall"
	"unsafe"
)

func cstring(p *byte) string {
	if p == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func linkFlags(rawFlags uint32) Flags {
	var f Flags
	if rawFlags&syscall.IFF_UP != 0 {
		f |= FlagUp
	}
	if rawFlags&syscall.IFF_RUNNING != 0 {
		f |= FlagRunning
	}
	if rawFlags&syscall.IFF_BROADCAST != 0 {
		f |= FlagBroadcast
	}
	if rawFlags&syscall.IFF_LOOPBACK != 0 {
		f |= FlagLoopback
	}
	if rawFlags&syscall.IFF_POINTOPOINT != 0 {
		f |= FlagPointToPoint
	}
	if rawFlags&syscall.IFF_MULTICAST != 0 {
		f |= FlagMulticast
	}
	return f
}

func interfaceTable(ifindex int) ([]Interface, error) {
	var ifas *unix.Ifaddrs
	if err := unix.Getifaddrs(&ifas); err != nil {
		return nil, err
	}
	defer unix.Freeifaddrs(ifas)

	var ift []Interface
	seen := make(map[string]bool)
	for ifa := ifas; ifa != nil; ifa = ifa.Next {
		name := cstring(ifa.Name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		idx := int(unix.IfNametoindex(ifa.Name))
		if ifindex != 0 && idx != ifindex {
			continue
		}
		ift = append(ift, Interface{
			Index: idx,
			Name:  name,
			Flags: linkFlags(ifa.Flags),
		})
	}
	return ift, nil
}

func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	var ifas *unix.Ifaddrs
	if err := unix.Getifaddrs(&ifas); err != nil {
		return nil, err
	}
	defer unix.Freeifaddrs(ifas)

	var ifat []Addr
	for ifa := ifas; ifa != nil; ifa = ifa.Next {
		if ifa.Addr == nil {
			continue
		}
		if ifi != nil && cstring(ifa.Name) != ifi.Name {
			continue
		}
		switch ifa.Addr.Addr.Family {
		case syscall.AF_INET:
			sa := (*syscall.RawSockaddrInet4)(unsafe.Pointer(ifa.Addr))
			ip := IPv4(sa.Addr[0], sa.Addr[1], sa.Addr[2], sa.Addr[3])
			var mask IPMask
			if ifa.Netmask != nil {
				nm := (*syscall.RawSockaddrInet4)(unsafe.Pointer(ifa.Netmask))
				mask = IPv4Mask(nm.Addr[0], nm.Addr[1], nm.Addr[2], nm.Addr[3])
			}
			ifat = append(ifat, &IPNet{IP: ip, Mask: mask})
		case syscall.AF_INET6:
			sa := (*syscall.RawSockaddrInet6)(unsafe.Pointer(ifa.Addr))
			ip := make(IP, IPv6len)
			copy(ip, sa.Addr[:])
			var mask IPMask
			if ifa.Netmask != nil {
				nm := (*syscall.RawSockaddrInet6)(unsafe.Pointer(ifa.Netmask))
				mask = make(IPMask, IPv6len)
				copy(mask, nm.Addr[:])
			}
			ifat = append(ifat, &IPNet{IP: ip, Mask: mask})
		}
	}
	return ifat, nil
}

func interfaceMulticastAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, nil
}
