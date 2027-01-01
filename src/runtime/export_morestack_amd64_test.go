// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64

package runtime

import (
	"internal/abi"
	"unsafe"
)

func MorestackUnspillInfo() (start uintptr, size int, code []byte, validEntry bool) {
	start = abi.FuncPCABI0(morestack_unspill)
	f := findfunc(start)
	validEntry = f.valid() && f.entry() == start
	code = unsafe.Slice((*byte)(unsafe.Pointer(start)), morestackUnspillSize)
	return start, morestackUnspillSize, code, validEntry
}

var IsMorestackUnspill = isMorestackUnspill
