// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd && amd64 && !gccgo

package unix

import (
	"syscall"
	"unsafe"
)

//go:cgo_import_dynamic libc_ioctl ioctl "libc.so.0.3"
//go:linkname libc_ioctl libc_ioctl

var libc_ioctl uintptr

func sysvicall6(trap, nargs, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err syscall.Errno)

const (
	IGNBRK     = 0x1
	BRKINT     = 0x2
	PARMRK     = 0x8
	ISTRIP     = 0x20
	INLCR      = 0x40
	IGNCR      = 0x80
	ICRNL      = 0x100
	IXON       = 0x200
	OPOST      = 0x1
	ECHO       = 0x8
	ECHONL     = 0x10
	ICANON     = 0x100
	ISIG       = 0x80
	IEXTEN     = 0x400
	CSIZE      = 0x300
	PARENB     = 0x1000
	CS8        = 0x300
	VMIN       = 0x10
	VTIME      = 0x11
	TIOCGWINSZ = 0x50200768
	TIOCGETA   = 0x62251713
	TIOCSETA   = 0xa2251714
)

type Termios = syscall.Termios

type Winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

type Utsname struct {
	Sysname  [1024]byte
	Nodename [1024]byte
	Release  [1024]byte
	Version  [1024]byte
	Machine  [1024]byte
}

func ioctl(fd int, req uint, arg uintptr) error {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_ioctl)), 3, uintptr(fd), uintptr(req), arg, 0, 0, 0)
	if int32(r0) == -1 {
		return e1
	}
	return nil
}

func ioctlPtr(fd int, req uint, arg unsafe.Pointer) error {
	return ioctl(fd, req, uintptr(arg))
}

func Uname(buf *Utsname) error {
	return syscall.Uname((*syscall.Utsname)(unsafe.Pointer(buf)))
}

func Mkfifo(path string, mode uint32) error {
	return syscall.Mknod(path, syscall.S_IFIFO|mode, 0)
}

func Read(fd int, p []byte) (int, error) {
	return syscall.Read(fd, p)
}
