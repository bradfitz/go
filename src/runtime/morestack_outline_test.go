// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime_test

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// Each growR* function takes k integer/pointer register arguments and has a
// large local frame so calling it recursively forces stack growth (copystack),
// exercising runtime.morestack_noctxt_r1..r9 and pointer adjustment in spill slots.

//go:noinline
func growR1(p1 *int) int {
	var buf [4096]byte
	buf[0] = byte(*p1)
	if *p1 <= 0 {
		runtime.GC()
		return int(buf[0])
	}
	*p1--
	return growR1(p1) + int(buf[0])
}

//go:noinline
func growR2(p1, p2 *int) int {
	var buf [4096]byte
	buf[0] = byte(*p1 + *p2)
	if *p1 <= 0 {
		runtime.GC()
		return *p2
	}
	*p1--
	return growR2(p1, p2) + int(buf[0]) - int(buf[0])
}

//go:noinline
func growR3(p1, p2, p3 *int) int {
	var buf [4096]byte
	buf[0] = byte(*p1 + *p2 + *p3)
	if *p1 <= 0 {
		runtime.GC()
		return *p2 + *p3
	}
	*p1--
	return growR3(p1, p2, p3) + int(buf[0]) - int(buf[0])
}

//go:noinline
func growR4(p1, p2, p3, p4 *int) int {
	var buf [4096]byte
	buf[0] = byte(*p1)
	if *p1 <= 0 {
		runtime.GC()
		return *p2 + *p3 + *p4
	}
	*p1--
	return growR4(p1, p2, p3, p4) + int(buf[0]) - int(buf[0])
}

//go:noinline
func growR5(p1, p2, p3, p4, p5 *int) int {
	var buf [4096]byte
	buf[0] = byte(*p1)
	if *p1 <= 0 {
		runtime.GC()
		return *p2 + *p3 + *p4 + *p5
	}
	*p1--
	return growR5(p1, p2, p3, p4, p5) + int(buf[0]) - int(buf[0])
}

//go:noinline
func growR6(p1, p2, p3, p4, p5, p6 *int) int {
	var buf [4096]byte
	buf[0] = byte(*p1)
	if *p1 <= 0 {
		runtime.GC()
		return *p2 + *p3 + *p4 + *p5 + *p6
	}
	*p1--
	return growR6(p1, p2, p3, p4, p5, p6) + int(buf[0]) - int(buf[0])
}

//go:noinline
func growR7(p1, p2, p3, p4, p5, p6, p7 *int) int {
	var buf [4096]byte
	buf[0] = byte(*p1)
	if *p1 <= 0 {
		runtime.GC()
		return *p2 + *p3 + *p4 + *p5 + *p6 + *p7
	}
	*p1--
	return growR7(p1, p2, p3, p4, p5, p6, p7) + int(buf[0]) - int(buf[0])
}

//go:noinline
func growR8(p1, p2, p3, p4, p5, p6, p7, p8 *int) int {
	var buf [4096]byte
	buf[0] = byte(*p1)
	if *p1 <= 0 {
		runtime.GC()
		return *p2 + *p3 + *p4 + *p5 + *p6 + *p7 + *p8
	}
	*p1--
	return growR8(p1, p2, p3, p4, p5, p6, p7, p8) + int(buf[0]) - int(buf[0])
}

//go:noinline
func growR9(p1, p2, p3, p4, p5, p6, p7, p8, p9 *int) int {
	var buf [4096]byte
	buf[0] = byte(*p1)
	if *p1 <= 0 {
		runtime.GC()
		return *p2 + *p3 + *p4 + *p5 + *p6 + *p7 + *p8 + *p9
	}
	*p1--
	return growR9(p1, p2, p3, p4, p5, p6, p7, p8, p9) + int(buf[0]) - int(buf[0])
}

//go:noinline
func growSubword(p1 *int, b bool, p2 *int, u16 uint16, p3 *int, u32 uint32, p4 *int) int {
	var buf [4096]byte
	buf[0] = byte(*p1)
	if *p1 <= 0 {
		runtime.GC()
		v := *p2 + *p3 + *p4 + int(u16) + int(u32)
		if b {
			v += 1000
		}
		return v
	}
	*p1--
	return growSubword(p1, b, p2, u16, p3, u32, p4) + int(buf[0]) - int(buf[0])
}

func TestMorestackOutlineSpills(t *testing.T) {
	// Run on a fresh goroutine with a small initial stack so every call triggers stack growth.
	done := make(chan error, 1)
	go func() {
		a := [9]int{6, 10, 20, 30, 40, 50, 60, 70, 80}
		// Keep a on stack and pass stack pointers into growR1..growR9 so copystack must adjust them.
		d := 6
		_ = growR1(&d)
		d = 6
		if got := growR2(&d, &a[1]); got != 10 {
			done <- fmt.Errorf("growR2=%d, want 10", got)
			return
		}
		d = 6
		if got := growR3(&d, &a[1], &a[2]); got != 30 {
			done <- fmt.Errorf("growR3=%d, want 30", got)
			return
		}
		d = 6
		if got := growR4(&d, &a[1], &a[2], &a[3]); got != 60 {
			done <- fmt.Errorf("growR4=%d, want 60", got)
			return
		}
		d = 6
		if got := growR5(&d, &a[1], &a[2], &a[3], &a[4]); got != 100 {
			done <- fmt.Errorf("growR5=%d, want 100", got)
			return
		}
		d = 6
		if got := growR6(&d, &a[1], &a[2], &a[3], &a[4], &a[5]); got != 150 {
			done <- fmt.Errorf("growR6=%d, want 150", got)
			return
		}
		d = 6
		if got := growR7(&d, &a[1], &a[2], &a[3], &a[4], &a[5], &a[6]); got != 210 {
			done <- fmt.Errorf("growR7=%d, want 210", got)
			return
		}
		d = 6
		if got := growR8(&d, &a[1], &a[2], &a[3], &a[4], &a[5], &a[6], &a[7]); got != 280 {
			done <- fmt.Errorf("growR8=%d, want 280", got)
			return
		}
		d = 6
		if got := growR9(&d, &a[1], &a[2], &a[3], &a[4], &a[5], &a[6], &a[7], &a[8]); got != 360 {
			done <- fmt.Errorf("growR9=%d, want 360", got)
			return
		}
		d = 6
		if got := growSubword(&d, true, &a[1], 0x1234, &a[2], 0x5678, &a[3]); got != 10+20+30+0x1234+0x5678+1000 {
			done <- fmt.Errorf("growSubword=%d", got)
			return
		}

		// Exercise closure (morestack_r1..r9) with live closure context DX.
		captured := 777
		var rec func(p1, p2, p3, p4, p5, p6, p7, p8, p9 *int) int
		rec = func(p1, p2, p3, p4, p5, p6, p7, p8, p9 *int) int {
			var buf [4096]byte
			buf[0] = byte(*p1)
			if *p1 <= 0 {
				runtime.GC()
				return captured + *p2 + *p3 + *p4 + *p5 + *p6 + *p7 + *p8 + *p9
			}
			*p1--
			return rec(p1, p2, p3, p4, p5, p6, p7, p8, p9) + int(buf[0]) - int(buf[0])
		}
		d = 6
		if got := rec(&d, &a[1], &a[2], &a[3], &a[4], &a[5], &a[6], &a[7], &a[8]); got != 777+360 {
			done <- fmt.Errorf("closure rec=%d, want %d", got, 777+360)
			return
		}
		done <- nil
	}()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestMorestackUnspillHiddenFromStackTrace(t *testing.T) {
	// Spawn busy goroutines calling functions that use morestack_noctxt_r4
	// while repeatedly taking full goroutine stack dumps to verify
	// runtime.morestack_unspill never leaks into stack traces.
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a, b, c := 1, 2, 3
			for {
				select {
				case <-stop:
					return
				default:
					d := 2
					_ = growR4(&d, &a, &b, &c)
				}
			}
		}()
	}

	buf := make([]byte, 1<<20)
	for i := 0; i < 50; i++ {
		n := runtime.Stack(buf, true)
		if strings.Contains(string(buf[:n]), "morestack_unspill") {
			close(stop)
			wg.Wait()
			t.Fatalf("runtime.morestack_unspill leaked into stack trace:\n%s", buf[:n])
		}
		runtime.Gosched()
	}
	close(stop)
	wg.Wait()
}
