// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64

package runtime_test

import (
	"runtime"
	"testing"
)

func TestMorestackUnspillLayout(t *testing.T) {
	start, size, code, validEntry := runtime.MorestackUnspillInfo()
	if !validEntry {
		t.Fatalf("findfunc(morestack_unspill) invalid for start=%#x", start)
	}
	if !runtime.IsMorestackUnspill(start) || !runtime.IsMorestackUnspill(start+uintptr(size)-1) {
		t.Fatalf("IsMorestackUnspill bounds check failed for [%#x, %#x)", start, start+uintptr(size))
	}
	if runtime.IsMorestackUnspill(start-1) || runtime.IsMorestackUnspill(start+uintptr(size)) {
		t.Fatalf("IsMorestackUnspill out-of-bounds returned true")
	}

	// Verify all 9 5-byte MOVQ disp8(SP), reg instructions (REX 0x48/0x4c, opcode 0x8b, SIB 0x24, disp8 = 0x50 - 8*i).
	for i := 0; i < 9; i++ {
		off := i * 5
		rex := code[off]
		op := code[off+1]
		sib := code[off+3]
		disp := code[off+4]
		wantDisp := byte(80 - 8*i)
		if (rex != 0x48 && rex != 0x4c) || op != 0x8b || sib != 0x24 || disp != wantDisp {
			t.Fatalf("unexpected instruction at offset %d: % x (want disp %#x)", off, code[off:off+5], wantDisp)
		}
	}
	if code[size-1] != 0xc3 {
		t.Fatalf("expected RET (0xc3) at offset %d, got %#x", size-1, code[size-1])
	}
}
