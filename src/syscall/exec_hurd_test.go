// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package syscall

import "unsafe"

func Tcgetpgrp(fd int) (pgid int32, err error) {
	if errno := ioctl(uintptr(fd), TIOCGPGRP, uintptr(unsafe.Pointer(&pgid))); errno != 0 {
		return -1, errno
	}
	return pgid, nil
}

func Tcsetpgrp(fd int, pgid int32) error {
	if errno := ioctl(uintptr(fd), TIOCSPGRP, uintptr(unsafe.Pointer(&pgid))); errno != 0 {
		return errno
	}
	return nil
}
