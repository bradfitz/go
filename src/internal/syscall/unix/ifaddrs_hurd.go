// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package unix

import (
	"syscall"
	"unsafe"
)

//go:cgo_import_dynamic libc_getifaddrs getifaddrs "libc.so.0.3"
//go:cgo_import_dynamic libc_freeifaddrs freeifaddrs "libc.so.0.3"
//go:cgo_import_dynamic libc_if_nametoindex if_nametoindex "libc.so.0.3"

//go:linkname procGetifaddrs libc_getifaddrs
//go:linkname procFreeifaddrs libc_freeifaddrs
//go:linkname procIfNametoindex libc_if_nametoindex

var (
	procGetifaddrs,
	procFreeifaddrs,
	procIfNametoindex uintptr
)

// Ifaddrs matches Hurd's struct ifaddrs in <ifaddrs.h> (56 bytes).
type Ifaddrs struct {
	Next    *Ifaddrs
	Name    *byte
	Flags   uint32
	_pad0   uint32
	Addr    *syscall.RawSockaddrAny
	Netmask *syscall.RawSockaddrAny
	Ifu     *syscall.RawSockaddrAny
	Data    unsafe.Pointer
}

func Getifaddrs(ifap **Ifaddrs) error {
	r0, _, errno := syscall6(uintptr(unsafe.Pointer(&procGetifaddrs)), 1, uintptr(unsafe.Pointer(ifap)), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		return errno
	}
	return nil
}

func Freeifaddrs(ifa *Ifaddrs) {
	syscall6(uintptr(unsafe.Pointer(&procFreeifaddrs)), 1, uintptr(unsafe.Pointer(ifa)), 0, 0, 0, 0, 0)
}

func IfNametoindex(name *byte) uint32 {
	r0, _, _ := syscall6(uintptr(unsafe.Pointer(&procIfNametoindex)), 1, uintptr(unsafe.Pointer(name)), 0, 0, 0, 0, 0)
	return uint32(r0)
}
