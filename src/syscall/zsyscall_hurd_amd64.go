// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syscall

import "unsafe"

//go:cgo_import_dynamic libc_accept accept "libc.so.0.3"
//go:cgo_import_dynamic libc_accept4 accept4 "libc.so.0.3"
//go:cgo_import_dynamic libc_access access "libc.so.0.3"
//go:cgo_import_dynamic libc_bind bind "libc.so.0.3"
//go:cgo_import_dynamic libc_chdir chdir "libc.so.0.3"
//go:cgo_import_dynamic libc_chmod chmod "libc.so.0.3"
//go:cgo_import_dynamic libc_chown chown "libc.so.0.3"
//go:cgo_import_dynamic libc_chroot chroot "libc.so.0.3"
//go:cgo_import_dynamic libc_close close "libc.so.0.3"
//go:cgo_import_dynamic libc_closedir closedir "libc.so.0.3"
//go:cgo_import_dynamic libc_connect connect "libc.so.0.3"
//go:cgo_import_dynamic libc_dup dup "libc.so.0.3"
//go:cgo_import_dynamic libc_dup2 dup2 "libc.so.0.3"
//go:cgo_import_dynamic libc_fchdir fchdir "libc.so.0.3"
//go:cgo_import_dynamic libc_fchmod fchmod "libc.so.0.3"
//go:cgo_import_dynamic libc_fchown fchown "libc.so.0.3"
//go:cgo_import_dynamic libc_fcntl fcntl "libc.so.0.3"
//go:cgo_import_dynamic libc_fdopendir fdopendir "libc.so.0.3"
//go:cgo_import_dynamic libc_fpathconf fpathconf "libc.so.0.3"
//go:cgo_import_dynamic libc_fstat fstat "libc.so.0.3"
//go:cgo_import_dynamic libc_fsync fsync "libc.so.0.3"
//go:cgo_import_dynamic libc_ftruncate ftruncate "libc.so.0.3"
//go:cgo_import_dynamic libc_getcwd getcwd "libc.so.0.3"
//go:cgo_import_dynamic libc_getegid getegid "libc.so.0.3"
//go:cgo_import_dynamic libc_geteuid geteuid "libc.so.0.3"
//go:cgo_import_dynamic libc_getgid getgid "libc.so.0.3"
//go:cgo_import_dynamic libc_getgroups getgroups "libc.so.0.3"
//go:cgo_import_dynamic libc_getpeername getpeername "libc.so.0.3"
//go:cgo_import_dynamic libc_getpgid getpgid "libc.so.0.3"
//go:cgo_import_dynamic libc_getpid getpid "libc.so.0.3"
//go:cgo_import_dynamic libc_getppid getppid "libc.so.0.3"
//go:cgo_import_dynamic libc_getpriority getpriority "libc.so.0.3"
//go:cgo_import_dynamic libc_getrlimit getrlimit "libc.so.0.3"
//go:cgo_import_dynamic libc_getrusage getrusage "libc.so.0.3"
//go:cgo_import_dynamic libc_getsockname getsockname "libc.so.0.3"
//go:cgo_import_dynamic libc_getsockopt getsockopt "libc.so.0.3"
//go:cgo_import_dynamic libc_gettimeofday gettimeofday "libc.so.0.3"
//go:cgo_import_dynamic libc_getuid getuid "libc.so.0.3"
//go:cgo_import_dynamic libc_kill kill "libc.so.0.3"
//go:cgo_import_dynamic libc_lchown lchown "libc.so.0.3"
//go:cgo_import_dynamic libc_link link "libc.so.0.3"
//go:cgo_import_dynamic libc_listen listen "libc.so.0.3"
//go:cgo_import_dynamic libc_lseek lseek "libc.so.0.3"
//go:cgo_import_dynamic libc_lstat lstat "libc.so.0.3"
//go:cgo_import_dynamic libc_mkdir mkdir "libc.so.0.3"
//go:cgo_import_dynamic libc_mknod mknod "libc.so.0.3"
//go:cgo_import_dynamic libc_mmap mmap "libc.so.0.3"
//go:cgo_import_dynamic libc_munmap munmap "libc.so.0.3"
//go:cgo_import_dynamic libc_nanosleep nanosleep "libc.so.0.3"
//go:cgo_import_dynamic libc_open open "libc.so.0.3"
//go:cgo_import_dynamic libc_pathconf pathconf "libc.so.0.3"
//go:cgo_import_dynamic libc_pipe2 pipe2 "libc.so.0.3"
//go:cgo_import_dynamic libc_pread pread "libc.so.0.3"
//go:cgo_import_dynamic libc_pwrite pwrite "libc.so.0.3"
//go:cgo_import_dynamic libc_read read "libc.so.0.3"
//go:cgo_import_dynamic libc_readdir readdir "libc.so.0.3"
//go:cgo_import_dynamic libc_readlink readlink "libc.so.0.3"
//go:cgo_import_dynamic libc_recvfrom recvfrom "libc.so.0.3"
//go:cgo_import_dynamic libc_recvmsg recvmsg "libc.so.0.3"
//go:cgo_import_dynamic libc_rename rename "libc.so.0.3"
//go:cgo_import_dynamic libc_rmdir rmdir "libc.so.0.3"
//go:cgo_import_dynamic libc_sendmsg sendmsg "libc.so.0.3"
//go:cgo_import_dynamic libc_sendto sendto "libc.so.0.3"
//go:cgo_import_dynamic libc_setegid setegid "libc.so.0.3"
//go:cgo_import_dynamic libc_seteuid seteuid "libc.so.0.3"
//go:cgo_import_dynamic libc_setgid setgid "libc.so.0.3"
//go:cgo_import_dynamic libc_setgroups setgroups "libc.so.0.3"
//go:cgo_import_dynamic libc_setpgid setpgid "libc.so.0.3"
//go:cgo_import_dynamic libc_setpriority setpriority "libc.so.0.3"
//go:cgo_import_dynamic libc_setregid setregid "libc.so.0.3"
//go:cgo_import_dynamic libc_setreuid setreuid "libc.so.0.3"
//go:cgo_import_dynamic libc_setrlimit setrlimit "libc.so.0.3"
//go:cgo_import_dynamic libc_setsid setsid "libc.so.0.3"
//go:cgo_import_dynamic libc_setsockopt setsockopt "libc.so.0.3"
//go:cgo_import_dynamic libc_setuid setuid "libc.so.0.3"
//go:cgo_import_dynamic libc_shutdown shutdown "libc.so.0.3"
//go:cgo_import_dynamic libc_socket socket "libc.so.0.3"
//go:cgo_import_dynamic libc_socketpair socketpair "libc.so.0.3"
//go:cgo_import_dynamic libc_stat stat "libc.so.0.3"
//go:cgo_import_dynamic libc_symlink symlink "libc.so.0.3"
//go:cgo_import_dynamic libc_sync sync "libc.so.0.3"
//go:cgo_import_dynamic libc_truncate truncate "libc.so.0.3"
//go:cgo_import_dynamic libc_umask umask "libc.so.0.3"
//go:cgo_import_dynamic libc_uname uname "libc.so.0.3"
//go:cgo_import_dynamic libc_unlink unlink "libc.so.0.3"
//go:cgo_import_dynamic libc_unlinkat unlinkat "libc.so.0.3"
//go:cgo_import_dynamic libc_utimensat utimensat "libc.so.0.3"
//go:cgo_import_dynamic libc_utimes utimes "libc.so.0.3"
//go:cgo_import_dynamic libc_write write "libc.so.0.3"
//go:cgo_import_dynamic libc_writev writev "libc.so.0.3"

//go:linkname libc_accept libc_accept
//go:linkname libc_accept4 libc_accept4
//go:linkname libc_access libc_access
//go:linkname libc_bind libc_bind
//go:linkname libc_chdir libc_chdir
//go:linkname libc_chmod libc_chmod
//go:linkname libc_chown libc_chown
//go:linkname libc_chroot libc_chroot
//go:linkname libc_close libc_close
//go:linkname libc_closedir libc_closedir
//go:linkname libc_connect libc_connect
//go:linkname libc_dup libc_dup
//go:linkname libc_dup2 libc_dup2
//go:linkname libc_fchdir libc_fchdir
//go:linkname libc_fchmod libc_fchmod
//go:linkname libc_fchown libc_fchown
//go:linkname libc_fcntl libc_fcntl
//go:linkname libc_fdopendir libc_fdopendir
//go:linkname libc_fpathconf libc_fpathconf
//go:linkname libc_fstat libc_fstat
//go:linkname libc_fsync libc_fsync
//go:linkname libc_ftruncate libc_ftruncate
//go:linkname libc_getcwd libc_getcwd
//go:linkname libc_getegid libc_getegid
//go:linkname libc_geteuid libc_geteuid
//go:linkname libc_getgid libc_getgid
//go:linkname libc_getgroups libc_getgroups
//go:linkname libc_getpeername libc_getpeername
//go:linkname libc_getpgid libc_getpgid
//go:linkname libc_getpid libc_getpid
//go:linkname libc_getppid libc_getppid
//go:linkname libc_getpriority libc_getpriority
//go:linkname libc_getrlimit libc_getrlimit
//go:linkname libc_getrusage libc_getrusage
//go:linkname libc_getsockname libc_getsockname
//go:linkname libc_getsockopt libc_getsockopt
//go:linkname libc_gettimeofday libc_gettimeofday
//go:linkname libc_getuid libc_getuid
//go:linkname libc_kill libc_kill
//go:linkname libc_lchown libc_lchown
//go:linkname libc_link libc_link
//go:linkname libc_listen libc_listen
//go:linkname libc_lseek libc_lseek
//go:linkname libc_lstat libc_lstat
//go:linkname libc_mkdir libc_mkdir
//go:linkname libc_mknod libc_mknod
//go:linkname libc_mmap libc_mmap
//go:linkname libc_munmap libc_munmap
//go:linkname libc_nanosleep libc_nanosleep
//go:linkname libc_open libc_open
//go:linkname libc_pathconf libc_pathconf
//go:linkname libc_pipe2 libc_pipe2
//go:linkname libc_pread libc_pread
//go:linkname libc_pwrite libc_pwrite
//go:linkname libc_read libc_read
//go:linkname libc_readdir libc_readdir
//go:linkname libc_readlink libc_readlink
//go:linkname libc_recvfrom libc_recvfrom
//go:linkname libc_recvmsg libc_recvmsg
//go:linkname libc_rename libc_rename
//go:linkname libc_rmdir libc_rmdir
//go:linkname libc_sendmsg libc_sendmsg
//go:linkname libc_sendto libc_sendto
//go:linkname libc_setegid libc_setegid
//go:linkname libc_seteuid libc_seteuid
//go:linkname libc_setgid libc_setgid
//go:linkname libc_setgroups libc_setgroups
//go:linkname libc_setpgid libc_setpgid
//go:linkname libc_setpriority libc_setpriority
//go:linkname libc_setregid libc_setregid
//go:linkname libc_setreuid libc_setreuid
//go:linkname libc_setrlimit libc_setrlimit
//go:linkname libc_setsid libc_setsid
//go:linkname libc_setsockopt libc_setsockopt
//go:linkname libc_setuid libc_setuid
//go:linkname libc_shutdown libc_shutdown
//go:linkname libc_socket libc_socket
//go:linkname libc_socketpair libc_socketpair
//go:linkname libc_stat libc_stat
//go:linkname libc_symlink libc_symlink
//go:linkname libc_sync libc_sync
//go:linkname libc_truncate libc_truncate
//go:linkname libc_umask libc_umask
//go:linkname libc_uname libc_uname
//go:linkname libc_unlink libc_unlink
//go:linkname libc_unlinkat libc_unlinkat
//go:linkname libc_utimensat libc_utimensat
//go:linkname libc_utimes libc_utimes
//go:linkname libc_write libc_write
//go:linkname libc_writev libc_writev

var (
	libc_accept,
	libc_accept4,
	libc_access,
	libc_bind,
	libc_chdir,
	libc_chmod,
	libc_chown,
	libc_chroot,
	libc_close,
	libc_closedir,
	libc_connect,
	libc_dup,
	libc_dup2,
	libc_fchdir,
	libc_fchmod,
	libc_fchown,
	libc_fcntl,
	libc_fdopendir,
	libc_fpathconf,
	libc_fstat,
	libc_fsync,
	libc_ftruncate,
	libc_getcwd,
	libc_getegid,
	libc_geteuid,
	libc_getgid,
	libc_getgroups,
	libc_getpeername,
	libc_getpgid,
	libc_getpid,
	libc_getppid,
	libc_getpriority,
	libc_getrlimit,
	libc_getrusage,
	libc_getsockname,
	libc_getsockopt,
	libc_gettimeofday,
	libc_getuid,
	libc_kill,
	libc_lchown,
	libc_link,
	libc_listen,
	libc_lseek,
	libc_lstat,
	libc_mkdir,
	libc_mknod,
	libc_mmap,
	libc_munmap,
	libc_nanosleep,
	libc_open,
	libc_pathconf,
	libc_pipe2,
	libc_pread,
	libc_pwrite,
	libc_read,
	libc_readdir,
	libc_readlink,
	libc_recvfrom,
	libc_recvmsg,
	libc_rename,
	libc_rmdir,
	libc_sendmsg,
	libc_sendto,
	libc_setegid,
	libc_seteuid,
	libc_setgid,
	libc_setgroups,
	libc_setpgid,
	libc_setpriority,
	libc_setregid,
	libc_setreuid,
	libc_setrlimit,
	libc_setsid,
	libc_setsockopt,
	libc_setuid,
	libc_shutdown,
	libc_socket,
	libc_socketpair,
	libc_stat,
	libc_symlink,
	libc_sync,
	libc_truncate,
	libc_umask,
	libc_uname,
	libc_unlink,
	libc_unlinkat,
	libc_utimensat,
	libc_utimes,
	libc_write,
	libc_writev uintptr
)

func pipe2(p *[2]_C_int, flags int) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_pipe2)), 2, uintptr(unsafe.Pointer(p)), uintptr(flags), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func accept4(s int, rsa *RawSockaddrAny, addrlen *_Socklen, flags int) (fd int, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_accept4)), 4, uintptr(s), uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(addrlen)), uintptr(flags), 0, 0)
	fd = int(int32(r0))
	if fd == -1 {
		err = errnoErr(e1)
	}
	return
}

func Getcwd(buf []byte) (n int, err error) {
	var _p0 *byte
	if len(buf) > 0 {
		_p0 = &buf[0]
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_getcwd)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(len(buf)), 0, 0, 0, 0)
	if r0 == 0 {
		err = errnoErr(e1)
		return 0, err
	}
	return clen(buf), nil
}

func getgroups(ngid int, gid *_Gid_t) (n int, err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_getgroups)), 2, uintptr(ngid), uintptr(unsafe.Pointer(gid)), 0, 0, 0, 0)
	n = int(int32(r0))
	if n == -1 {
		err = errnoErr(e1)
	}
	return
}

func setgroups(ngid int, gid *_Gid_t) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_setgroups)), 2, uintptr(ngid), uintptr(unsafe.Pointer(gid)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func fcntl(fd int, cmd int, arg int) (val int, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_fcntl)), 3, uintptr(fd), uintptr(cmd), uintptr(arg), 0, 0, 0)
	val = int(int32(r0))
	if val == -1 {
		err = errnoErr(e1)
	}
	return
}

func accept(s int, rsa *RawSockaddrAny, addrlen *_Socklen) (fd int, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_accept)), 3, uintptr(s), uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(addrlen)), 0, 0, 0)
	fd = int(int32(r0))
	if fd == -1 {
		err = errnoErr(e1)
	}
	return
}

func sendmsg(s int, msg *Msghdr, flags int) (n int, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_sendmsg)), 3, uintptr(s), uintptr(unsafe.Pointer(msg)), uintptr(flags), 0, 0, 0)
	n = int(r0)
	if n == -1 {
		err = errnoErr(e1)
	}
	return
}

func Access(path string, mode uint32) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_access)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(mode), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Chdir(path string) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_chdir)), 1, uintptr(unsafe.Pointer(_p0)), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Chmod(path string, mode uint32) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_chmod)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(mode), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Chown(path string, uid int, gid int) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_chown)), 3, uintptr(unsafe.Pointer(_p0)), uintptr(uid), uintptr(gid), 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Chroot(path string) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_chroot)), 1, uintptr(unsafe.Pointer(_p0)), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Close(fd int) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_close)), 1, uintptr(fd), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Dup(fd int) (nfd int, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_dup)), 1, uintptr(fd), 0, 0, 0, 0, 0)
	nfd = int(int32(r0))
	if nfd == -1 {
		err = errnoErr(e1)
	}
	return
}

func Dup2(oldfd int, newfd int) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_dup2)), 2, uintptr(oldfd), uintptr(newfd), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Fchdir(fd int) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_fchdir)), 1, uintptr(fd), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Fchmod(fd int, mode uint32) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_fchmod)), 2, uintptr(fd), uintptr(mode), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Fchown(fd int, uid int, gid int) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_fchown)), 3, uintptr(fd), uintptr(uid), uintptr(gid), 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Fpathconf(fd int, name int) (val int, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_fpathconf)), 2, uintptr(fd), uintptr(name), 0, 0, 0, 0)
	val = int(r0)
	if val == -1 && e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Fstat(fd int, stat *Stat_t) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_fstat)), 2, uintptr(fd), uintptr(unsafe.Pointer(stat)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Getgid() (gid int) {
	r0, _, _ := rawSysvicall6(uintptr(unsafe.Pointer(&libc_getgid)), 0, 0, 0, 0, 0, 0, 0)
	return int(r0)
}

func Getpid() (pid int) {
	r0, _, _ := rawSysvicall6(uintptr(unsafe.Pointer(&libc_getpid)), 0, 0, 0, 0, 0, 0, 0)
	return int(r0)
}

func Geteuid() (euid int) {
	r0, _, _ := sysvicall6(uintptr(unsafe.Pointer(&libc_geteuid)), 0, 0, 0, 0, 0, 0, 0)
	return int(r0)
}

func Getegid() (egid int) {
	r0, _, _ := sysvicall6(uintptr(unsafe.Pointer(&libc_getegid)), 0, 0, 0, 0, 0, 0, 0)
	return int(r0)
}

func Getppid() (ppid int) {
	r0, _, _ := sysvicall6(uintptr(unsafe.Pointer(&libc_getppid)), 0, 0, 0, 0, 0, 0, 0)
	return int(r0)
}

func Getpgid(pid int) (pgid int, err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_getpgid)), 1, uintptr(pid), 0, 0, 0, 0, 0)
	pgid = int(int32(r0))
	if pgid == -1 {
		err = errnoErr(e1)
	}
	return
}

func Getpriority(which int, who int) (n int, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_getpriority)), 2, uintptr(which), uintptr(who), 0, 0, 0, 0)
	n = int(int32(r0))
	if n == -1 && e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Getrlimit(which int, lim *Rlimit) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_getrlimit)), 2, uintptr(which), uintptr(unsafe.Pointer(lim)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Getrusage(who int, rusage *Rusage) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_getrusage)), 2, uintptr(who), uintptr(unsafe.Pointer(rusage)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Gettimeofday(tv *Timeval) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_gettimeofday)), 2, uintptr(unsafe.Pointer(tv)), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Getuid() (uid int) {
	r0, _, _ := rawSysvicall6(uintptr(unsafe.Pointer(&libc_getuid)), 0, 0, 0, 0, 0, 0, 0)
	return int(r0)
}

func Kill(pid int, signum Signal) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_kill)), 2, uintptr(pid), uintptr(signum), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Lchown(path string, uid int, gid int) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_lchown)), 3, uintptr(unsafe.Pointer(_p0)), uintptr(uid), uintptr(gid), 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Link(path string, link string) (err error) {
	var _p0, _p1 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	_p1, err = BytePtrFromString(link)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_link)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(unsafe.Pointer(_p1)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Listen(s int, backlog int) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_listen)), 2, uintptr(s), uintptr(backlog), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Lstat(path string, stat *Stat_t) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_lstat)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(unsafe.Pointer(stat)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Mkdir(path string, mode uint32) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_mkdir)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(mode), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Mknod(path string, mode uint32, dev int) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_mknod)), 3, uintptr(unsafe.Pointer(_p0)), uintptr(mode), uintptr(dev), 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Nanosleep(time *Timespec, leftover *Timespec) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_nanosleep)), 2, uintptr(unsafe.Pointer(time)), uintptr(unsafe.Pointer(leftover)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Open(path string, mode int, perm uint32) (fd int, err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_open)), 3, uintptr(unsafe.Pointer(_p0)), uintptr(mode), uintptr(perm), 0, 0, 0)
	fd = int(int32(r0))
	if fd == -1 {
		err = errnoErr(e1)
	}
	return
}

func Pathconf(path string, name int) (val int, err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_pathconf)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(name), 0, 0, 0, 0)
	val = int(r0)
	if val == -1 && e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func pread(fd int, p []byte, offset int64) (n int, err error) {
	var _p0 unsafe.Pointer
	if len(p) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_pread)), 4, uintptr(fd), uintptr(_p0), uintptr(len(p)), uintptr(offset), 0, 0)
	n = int(r0)
	if n == -1 {
		err = errnoErr(e1)
	}
	return
}

func pwrite(fd int, p []byte, offset int64) (n int, err error) {
	var _p0 unsafe.Pointer
	if len(p) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_pwrite)), 4, uintptr(fd), uintptr(_p0), uintptr(len(p)), uintptr(offset), 0, 0)
	n = int(r0)
	if n == -1 {
		err = errnoErr(e1)
	}
	return
}

func read(fd int, p []byte) (n int, err error) {
	var _p0 unsafe.Pointer
	if len(p) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_read)), 3, uintptr(fd), uintptr(_p0), uintptr(len(p)), 0, 0, 0)
	n = int(r0)
	if n == -1 {
		err = errnoErr(e1)
	}
	return
}

func Readlink(path string, buf []byte) (n int, err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	var _p1 unsafe.Pointer
	if len(buf) > 0 {
		_p1 = unsafe.Pointer(&buf[0])
	} else {
		_p1 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_readlink)), 3, uintptr(unsafe.Pointer(_p0)), uintptr(_p1), uintptr(len(buf)), 0, 0, 0)
	n = int(r0)
	if n == -1 {
		err = errnoErr(e1)
	}
	return
}

func Rename(from string, to string) (err error) {
	var _p0, _p1 *byte
	_p0, err = BytePtrFromString(from)
	if err != nil {
		return
	}
	_p1, err = BytePtrFromString(to)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_rename)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(unsafe.Pointer(_p1)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Rmdir(path string) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_rmdir)), 1, uintptr(unsafe.Pointer(_p0)), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Seek(fd int, offset int64, whence int) (newoffset int64, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_lseek)), 3, uintptr(fd), uintptr(offset), uintptr(whence), 0, 0, 0)
	newoffset = int64(r0)
	if newoffset == -1 {
		err = errnoErr(e1)
	}
	return
}

func Setegid(egid int) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_setegid)), 1, uintptr(egid), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Seteuid(euid int) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_seteuid)), 1, uintptr(euid), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Setgid(gid int) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_setgid)), 1, uintptr(gid), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Setpgid(pid int, pgid int) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_setpgid)), 2, uintptr(pid), uintptr(pgid), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Setpriority(which int, who int, prio int) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_setpriority)), 3, uintptr(which), uintptr(who), uintptr(prio), 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Setregid(rgid int, egid int) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_setregid)), 2, uintptr(rgid), uintptr(egid), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Setreuid(ruid int, euid int) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_setreuid)), 2, uintptr(ruid), uintptr(euid), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func setrlimit(which int, lim *Rlimit) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_setrlimit)), 2, uintptr(which), uintptr(unsafe.Pointer(lim)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Setsid() (pid int, err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_setsid)), 0, 0, 0, 0, 0, 0, 0)
	pid = int(int32(r0))
	if pid == -1 {
		err = errnoErr(e1)
	}
	return
}

func Setuid(uid int) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_setuid)), 1, uintptr(uid), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Shutdown(s int, how int) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_shutdown)), 2, uintptr(s), uintptr(how), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Stat(path string, stat *Stat_t) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_stat)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(unsafe.Pointer(stat)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Symlink(path string, link string) (err error) {
	var _p0, _p1 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	_p1, err = BytePtrFromString(link)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_symlink)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(unsafe.Pointer(_p1)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Sync() (err error) {
	sysvicall6(uintptr(unsafe.Pointer(&libc_sync)), 0, 0, 0, 0, 0, 0, 0)
	return nil
}

func Truncate(path string, length int64) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_truncate)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(length), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Fsync(fd int) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_fsync)), 1, uintptr(fd), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Ftruncate(fd int, length int64) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_ftruncate)), 2, uintptr(fd), uintptr(length), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Umask(newmask int) (oldmask int) {
	r0, _, _ := sysvicall6(uintptr(unsafe.Pointer(&libc_umask)), 1, uintptr(newmask), 0, 0, 0, 0, 0)
	return int(r0)
}

func Uname(buf *Utsname) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_uname)), 1, uintptr(unsafe.Pointer(buf)), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func Unlink(path string) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_unlink)), 1, uintptr(unsafe.Pointer(_p0)), 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func unlinkat(dirfd int, path string, flags int) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_unlinkat)), 3, uintptr(dirfd), uintptr(unsafe.Pointer(_p0)), uintptr(flags), 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func utimes(path string, times *[2]Timeval) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_utimes)), 2, uintptr(unsafe.Pointer(_p0)), uintptr(unsafe.Pointer(times)), 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func utimensat(dirfd int, path string, times *[2]Timespec, flag int) (err error) {
	var _p0 *byte
	_p0, err = BytePtrFromString(path)
	if err != nil {
		return
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_utimensat)), 4, uintptr(dirfd), uintptr(unsafe.Pointer(_p0)), uintptr(unsafe.Pointer(times)), uintptr(flag), 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func bind(s int, addr unsafe.Pointer, addrlen _Socklen) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_bind)), 3, uintptr(s), uintptr(addr), uintptr(addrlen), 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func connect(s int, addr unsafe.Pointer, addrlen _Socklen) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_connect)), 3, uintptr(s), uintptr(addr), uintptr(addrlen), 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func mmap(addr uintptr, length uintptr, prot int, flag int, fd int, pos int64) (ret uintptr, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_mmap)), 6, addr, length, uintptr(prot), uintptr(flag), uintptr(fd), uintptr(pos))
	ret = r0
	if ret == ^uintptr(0) {
		err = errnoErr(e1)
	}
	return
}

func munmap(addr uintptr, length uintptr) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_munmap)), 2, addr, length, 0, 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func sendto(s int, buf []byte, flags int, to unsafe.Pointer, addrlen _Socklen) (err error) {
	var _p0 unsafe.Pointer
	if len(buf) > 0 {
		_p0 = unsafe.Pointer(&buf[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_sendto)), 6, uintptr(s), uintptr(_p0), uintptr(len(buf)), uintptr(flags), uintptr(to), uintptr(addrlen))
	if int64(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func socket(domain int, typ int, proto int) (fd int, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_socket)), 3, uintptr(domain), uintptr(typ), uintptr(proto), 0, 0, 0)
	fd = int(int32(r0))
	if fd == -1 {
		err = errnoErr(e1)
	}
	return
}

func socketpair(domain int, typ int, proto int, fd *[2]int32) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_socketpair)), 4, uintptr(domain), uintptr(typ), uintptr(proto), uintptr(unsafe.Pointer(fd)), 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func write(fd int, p []byte) (n int, err error) {
	var _p0 unsafe.Pointer
	if len(p) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_write)), 3, uintptr(fd), uintptr(_p0), uintptr(len(p)), 0, 0, 0)
	n = int(r0)
	if n == -1 {
		err = errnoErr(e1)
	}
	return
}

func writev(fd int, iovecs []Iovec) (n uintptr, err error) {
	var _p0 unsafe.Pointer
	if len(iovecs) > 0 {
		_p0 = unsafe.Pointer(&iovecs[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_writev)), 3, uintptr(fd), uintptr(_p0), uintptr(len(iovecs)), 0, 0, 0)
	n = r0
	if int64(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func getsockopt(s int, level int, name int, val unsafe.Pointer, vallen *_Socklen) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_getsockopt)), 5, uintptr(s), uintptr(level), uintptr(name), uintptr(val), uintptr(unsafe.Pointer(vallen)), 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func getpeername(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (err error) {
	r0, _, e1 := rawSysvicall6(uintptr(unsafe.Pointer(&libc_getpeername)), 3, uintptr(fd), uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(addrlen)), 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func getsockname(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_getsockname)), 3, uintptr(fd), uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(addrlen)), 0, 0, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func setsockopt(s int, level int, name int, val unsafe.Pointer, vallen uintptr) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_setsockopt)), 5, uintptr(s), uintptr(level), uintptr(name), uintptr(val), vallen, 0)
	if int32(r0) == -1 {
		err = errnoErr(e1)
	}
	return
}

func recvfrom(fd int, p []byte, flags int, from *RawSockaddrAny, fromlen *_Socklen) (n int, err error) {
	var _p0 unsafe.Pointer
	if len(p) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_recvfrom)), 6, uintptr(fd), uintptr(_p0), uintptr(len(p)), uintptr(flags), uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(fromlen)))
	n = int(r0)
	if n == -1 {
		err = errnoErr(e1)
	}
	return
}

func recvmsg(s int, msg *Msghdr, flags int) (n int, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_recvmsg)), 3, uintptr(s), uintptr(unsafe.Pointer(msg)), uintptr(flags), 0, 0, 0)
	n = int(r0)
	if n == -1 {
		err = errnoErr(e1)
	}
	return
}

//go:linkname fdopendir
func fdopendir(fd int) (dir uintptr, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_fdopendir)), 1, uintptr(fd), 0, 0, 0, 0, 0)
	if r0 == 0 {
		return 0, errnoErr(e1)
	}
	return r0, nil
}

//go:linkname readdir
func readdir(dir uintptr) (ent *Dirent, err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_readdir)), 1, dir, 0, 0, 0, 0, 0)
	if r0 == 0 {
		if e1 != 0 {
			return nil, errnoErr(e1)
		}
		return nil, nil
	}
	return (*Dirent)(unsafe.Pointer(r0)), nil
}

//go:linkname closedir
func closedir(dir uintptr) (err error) {
	r0, _, e1 := sysvicall6(uintptr(unsafe.Pointer(&libc_closedir)), 1, dir, 0, 0, 0, 0, 0)
	if int32(r0) == -1 {
		return errnoErr(e1)
	}
	return nil
}
