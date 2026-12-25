// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"io"
	"runtime"
	"syscall"
	"unsafe"
)

// dirInfo holds the open DIR stream for a directory File.
type dirInfo struct {
	dir uintptr // pointer to DIR structure from dirent.h
}

func (d *dirInfo) close() {
	if d.dir == 0 {
		return
	}
	closedir(d.dir)
	d.dir = 0
}

func (f *File) readdir(n int, mode readdirMode) (names []string, dirents []DirEntry, infos []FileInfo, err error) {
	var d *dirInfo
	for {
		d = f.dirinfo.Load()
		if d != nil {
			break
		}
		dir, call, errno := f.pfd.OpenDir()
		if errno != nil {
			return nil, nil, nil, &PathError{Op: call, Path: f.name, Err: errno}
		}
		d = &dirInfo{dir: dir}
		if f.dirinfo.CompareAndSwap(nil, d) {
			break
		}
		d.close()
	}

	size := n
	if size <= 0 {
		size = 100
		n = -1
	}

	for len(names)+len(dirents)+len(infos) < size || n == -1 {
		ent, errno := readdir(d.dir)
		if errno != nil {
			if errno == syscall.EINTR {
				continue
			}
			return names, dirents, infos, &PathError{Op: "readdir", Path: f.name, Err: errno}
		}
		if ent == nil {
			break
		}
		if ent.Ino == 0 {
			continue
		}
		nameBytes := unsafe.Slice((*byte)(unsafe.Pointer(&ent.Name[0])), int(ent.Namlen))
		name := string(nameBytes)
		if name == "." || name == ".." {
			continue
		}
		if mode == readdirName {
			names = append(names, name)
		} else if mode == readdirDirEntry {
			de, err := newUnixDirent(f, name, dtToType(ent.Type))
			if IsNotExist(err) {
				continue
			}
			if err != nil {
				return nil, dirents, nil, err
			}
			dirents = append(dirents, de)
		} else {
			info, err := f.lstatat(name)
			if IsNotExist(err) {
				continue
			}
			if err != nil {
				return nil, nil, infos, err
			}
			infos = append(infos, info)
		}
		runtime.KeepAlive(f)
	}

	if n > 0 && len(names)+len(dirents)+len(infos) == 0 {
		return nil, nil, nil, io.EOF
	}
	return names, dirents, infos, nil
}

func dtToType(typ uint8) FileMode {
	switch typ {
	case syscall.DT_BLK:
		return ModeDevice
	case syscall.DT_CHR:
		return ModeDevice | ModeCharDevice
	case syscall.DT_DIR:
		return ModeDir
	case syscall.DT_FIFO:
		return ModeNamedPipe
	case syscall.DT_LNK:
		return ModeSymlink
	case syscall.DT_REG:
		return 0
	case syscall.DT_SOCK:
		return ModeSocket
	}
	return ^FileMode(0)
}

//go:linkname closedir syscall.closedir
func closedir(dir uintptr) (err error)

//go:linkname readdir syscall.readdir
func readdir(dir uintptr) (ent *syscall.Dirent, err error)
