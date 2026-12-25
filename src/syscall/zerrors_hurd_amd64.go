// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syscall

const (
	AF_UNSPEC = 0x0
	AF_UNIX   = 0x1
	AF_LOCAL  = 0x1
	AF_INET   = 0x2
	AF_INET6  = 0x1a

	SOCK_STREAM    = 0x1
	SOCK_DGRAM     = 0x2
	SOCK_RAW       = 0x3
	SOCK_SEQPACKET = 0x5
	SOCK_NONBLOCK  = 0x800
	SOCK_CLOEXEC   = 0x400000

	SOL_SOCKET = 0xffff

	SO_ACCEPTCONN = 0x2
	SO_REUSEADDR  = 0x4
	SO_KEEPALIVE  = 0x8
	SO_DONTROUTE  = 0x10
	SO_BROADCAST  = 0x20
	SO_LINGER     = 0x80
	SO_OOBINLINE  = 0x100
	SO_REUSEPORT  = 0x200
	SO_SNDBUF     = 0x1001
	SO_RCVBUF     = 0x1002
	SO_SNDLOWAT   = 0x1003
	SO_RCVLOWAT   = 0x1004
	SO_SNDTIMEO   = 0x1005
	SO_RCVTIMEO   = 0x1006
	SO_ERROR      = 0x1007
	SO_TYPE       = 0x1008

	IPPROTO_IP     = 0x0
	IPPROTO_ICMP   = 0x1
	IPPROTO_TCP    = 0x6
	IPPROTO_UDP    = 0x11
	IPPROTO_IPV6   = 0x29
	IPPROTO_ICMPV6 = 0x3a
	IPPROTO_RAW    = 0xff

	IP_TOS             = 0x3
	IP_TTL             = 0x4
	IP_MULTICAST_IF    = 0x9
	IP_MULTICAST_TTL   = 0xa
	IP_MULTICAST_LOOP  = 0xb
	IP_ADD_MEMBERSHIP  = 0xc
	IP_DROP_MEMBERSHIP = 0xd

	IPV6_UNICAST_HOPS   = 0x10
	IPV6_MULTICAST_IF   = 0x11
	IPV6_MULTICAST_HOPS = 0x12
	IPV6_MULTICAST_LOOP = 0x13
	IPV6_JOIN_GROUP     = 0x14
	IPV6_LEAVE_GROUP    = 0x15
	IPV6_V6ONLY         = 0x1a
	IPV6_TCLASS         = 0x43

	TCP_NODELAY   = 0x1
	TCP_MAXSEG    = 0x2
	TCP_KEEPIDLE  = 0x4
	TCP_KEEPINTVL = 0x5
	TCP_KEEPCNT   = 0x6

	MSG_OOB       = 0x1
	MSG_PEEK      = 0x2
	MSG_DONTROUTE = 0x4
	MSG_EOR       = 0x8
	MSG_TRUNC     = 0x10
	MSG_CTRUNC    = 0x20
	MSG_DONTWAIT  = 0x80
	MSG_NOSIGNAL  = 0x400

	SHUT_RD   = 0x0
	SHUT_WR   = 0x1
	SHUT_RDWR = 0x2

	SCM_RIGHTS = 0x1
	SOMAXCONN  = 0x1000

	O_RDONLY    = 0x1
	O_WRONLY    = 0x2
	O_RDWR      = 0x3
	O_ACCMODE   = 0x3
	O_NONBLOCK  = 0x8
	O_CREAT     = 0x10
	O_EXCL      = 0x20
	O_APPEND    = 0x100
	O_SYNC      = 0x400
	O_TRUNC     = 0x10000
	O_NOFOLLOW  = 0x100000
	O_DIRECTORY = 0x200000
	O_CLOEXEC   = 0x400000

	F_DUPFD         = 0x0
	F_GETFD         = 0x1
	F_SETFD         = 0x2
	F_GETFL         = 0x3
	F_SETFL         = 0x4
	F_GETLK         = 0x7
	F_SETLK         = 0x8
	F_SETLKW        = 0x9
	F_DUPFD_CLOEXEC = 0x406

	FD_CLOEXEC = 0x1

	F_RDLCK = 0x1
	F_WRLCK = 0x2
	F_UNLCK = 0x3

	_AT_FDCWD           = -100
	AT_FDCWD            = -100
	AT_SYMLINK_NOFOLLOW = 0x100
	AT_REMOVEDIR        = 0x200
	AT_EACCESS          = 0x200

	PROT_NONE  = 0x0
	PROT_EXEC  = 0x1
	PROT_WRITE = 0x2
	PROT_READ  = 0x4

	MAP_PRIVATE = 0x0
	MAP_FILE    = 0x1
	MAP_ANON    = 0x2
	MAP_SHARED  = 0x10
	MAP_FIXED   = 0x100

	S_IFMT   = 0xf000
	S_IFIFO  = 0x1000
	S_IFCHR  = 0x2000
	S_IFDIR  = 0x4000
	S_IFBLK  = 0x6000
	S_IFREG  = 0x8000
	S_IFLNK  = 0xa000
	S_IFSOCK = 0xc000
	S_ISUID  = 0x800
	S_ISGID  = 0x400
	S_ISVTX  = 0x200
	S_IRUSR  = 0x100
	S_IWUSR  = 0x80
	S_IXUSR  = 0x40
	S_IRWXU  = 0x1c0

	DT_UNKNOWN = 0x0
	DT_FIFO    = 0x1
	DT_CHR     = 0x2
	DT_DIR     = 0x4
	DT_BLK     = 0x6
	DT_REG     = 0x8
	DT_LNK     = 0xa
	DT_SOCK    = 0xc

	RLIMIT_CPU    = 0x0
	RLIMIT_FSIZE  = 0x1
	RLIMIT_DATA   = 0x2
	RLIMIT_STACK  = 0x3
	RLIMIT_CORE   = 0x4
	RLIMIT_NOFILE = 0x8
	RLIMIT_AS     = 0xa
	RLIM_INFINITY = 0x7fffffff

	RUSAGE_SELF     = 0x0
	RUSAGE_CHILDREN = -1

	PRIO_PROCESS = 0x0
	PRIO_PGRP    = 0x1
	PRIO_USER    = 0x2

	WNOHANG   = 0x1
	WUNTRACED = 0x2

	FIONBIO    = 0xa008007e
	TIOCGWINSZ = 0x50200768
	TIOCSPGRP  = 0xa0080776
	TIOCGPGRP  = 0x60080777
	TIOCSCTTY  = 0x761
	TIOCNOTTY  = 0x771
	TCIFLUSH   = 0x1
	TCOFLUSH   = 0x2
	TCIOFLUSH  = 0x3

	IFF_UP          = 0x1
	IFF_BROADCAST   = 0x2
	IFF_LOOPBACK    = 0x8
	IFF_POINTOPOINT = 0x10
	IFF_RUNNING     = 0x40
	IFF_MULTICAST   = 0x1000
)

// Errors (GNU Hurd Mach/POSIX error numbers start at 0x40000000).
const (
	EPERM           = Errno(0x40000001)
	ENOENT          = Errno(0x40000002)
	ESRCH           = Errno(0x40000003)
	EINTR           = Errno(0x40000004)
	EIO             = Errno(0x40000005)
	ENXIO           = Errno(0x40000006)
	E2BIG           = Errno(0x40000007)
	ENOEXEC         = Errno(0x40000008)
	EBADF           = Errno(0x40000009)
	ECHILD          = Errno(0x4000000a)
	EDEADLK         = Errno(0x4000000b)
	ENOMEM          = Errno(0x4000000c)
	EACCES          = Errno(0x4000000d)
	EFAULT          = Errno(0x4000000e)
	ENOTBLK         = Errno(0x4000000f)
	EBUSY           = Errno(0x40000010)
	EEXIST          = Errno(0x40000011)
	EXDEV           = Errno(0x40000012)
	ENODEV          = Errno(0x40000013)
	ENOTDIR         = Errno(0x40000014)
	EISDIR          = Errno(0x40000015)
	EINVAL          = Errno(0x40000016)
	ENFILE          = Errno(0x40000017)
	EMFILE          = Errno(0x40000018)
	ENOTTY          = Errno(0x40000019)
	ETXTBSY         = Errno(0x4000001a)
	EFBIG           = Errno(0x4000001b)
	ENOSPC          = Errno(0x4000001c)
	ESPIPE          = Errno(0x4000001d)
	EROFS           = Errno(0x4000001e)
	EMLINK          = Errno(0x4000001f)
	EPIPE           = Errno(0x40000020)
	EDOM            = Errno(0x40000021)
	ERANGE          = Errno(0x40000022)
	EAGAIN          = Errno(0x40000023)
	EWOULDBLOCK     = EAGAIN
	EINPROGRESS     = Errno(0x40000024)
	EALREADY        = Errno(0x40000025)
	ENOTSOCK        = Errno(0x40000026)
	EDESTADDRREQ    = Errno(0x40000027)
	EMSGSIZE        = Errno(0x40000028)
	EPROTOTYPE      = Errno(0x40000029)
	ENOPROTOOPT     = Errno(0x4000002a)
	EPROTONOSUPPORT = Errno(0x4000002b)
	ESOCKTNOSUPPORT = Errno(0x4000002c)
	EOPNOTSUPP      = Errno(0x4000002d)
	EPFNOSUPPORT    = Errno(0x4000002e)
	EAFNOSUPPORT    = Errno(0x4000002f)
	EADDRINUSE      = Errno(0x40000030)
	EADDRNOTAVAIL   = Errno(0x40000031)
	ENETDOWN        = Errno(0x40000032)
	ENETUNREACH     = Errno(0x40000033)
	ENETRESET       = Errno(0x40000034)
	ECONNABORTED    = Errno(0x40000035)
	ECONNRESET      = Errno(0x40000036)
	ENOBUFS         = Errno(0x40000037)
	EISCONN         = Errno(0x40000038)
	ENOTCONN        = Errno(0x40000039)
	ESHUTDOWN       = Errno(0x4000003a)
	ETOOMANYREFS    = Errno(0x4000003b)
	ETIMEDOUT       = Errno(0x4000003c)
	ECONNREFUSED    = Errno(0x4000003d)
	ELOOP           = Errno(0x4000003e)
	ENAMETOOLONG    = Errno(0x4000003f)
	EHOSTDOWN       = Errno(0x40000040)
	EHOSTUNREACH    = Errno(0x40000041)
	ENOTEMPTY       = Errno(0x40000042)
	EPROCLIM        = Errno(0x40000043)
	EUSERS          = Errno(0x40000044)
	EDQUOT          = Errno(0x40000045)
	ESTALE          = Errno(0x40000046)
	EREMOTE         = Errno(0x40000047)
	EBADRPC         = Errno(0x40000048)
	ERPCMISMATCH    = Errno(0x40000049)
	EPROGUNAVAIL    = Errno(0x4000004a)
	EPROGMISMATCH   = Errno(0x4000004b)
	EPROCUNAVAIL    = Errno(0x4000004c)
	ENOLCK          = Errno(0x4000004d)
	ENOSYS          = Errno(0x4000004e)
	EFTYPE          = Errno(0x4000004f)
	EAUTH           = Errno(0x40000050)
	ENEEDAUTH       = Errno(0x40000051)
	ELIBEXEC        = Errno(0x40000053)
	EBACKGROUND     = Errno(0x40000064)
	EDIED           = Errno(0x40000065)
	ED              = Errno(0x40000066)
	EGREGIOUS       = Errno(0x40000067)
	EIEIO           = Errno(0x40000068)
	EGRATUITOUS     = Errno(0x40000069)
	EILSEQ          = Errno(0x4000006a)
	EBADMSG         = Errno(0x4000006b)
	EIDRM           = Errno(0x4000006c)
	EMULTIHOP       = Errno(0x4000006d)
	ENODATA         = Errno(0x4000006e)
	ENOLINK         = Errno(0x4000006f)
	ENOMSG          = Errno(0x40000070)
	ENOSR           = Errno(0x40000071)
	ENOSTR          = Errno(0x40000072)
	EOVERFLOW       = Errno(0x40000073)
	EPROTO          = Errno(0x40000074)
	ETIME           = Errno(0x40000075)
	ENOTSUP         = Errno(0x40000076)
	ECANCELED       = Errno(0x40000077)
	EOWNERDEAD      = Errno(0x40000078)
	ENOTRECOVERABLE = Errno(0x40000079)
)

// Signals.
const (
	SIGHUP    = Signal(0x1)
	SIGINT    = Signal(0x2)
	SIGQUIT   = Signal(0x3)
	SIGILL    = Signal(0x4)
	SIGTRAP   = Signal(0x5)
	SIGABRT   = Signal(0x6)
	SIGIOT    = Signal(0x6)
	SIGEMT    = Signal(0x7)
	SIGFPE    = Signal(0x8)
	SIGKILL   = Signal(0x9)
	SIGBUS    = Signal(0xa)
	SIGSEGV   = Signal(0xb)
	SIGSYS    = Signal(0xc)
	SIGPIPE   = Signal(0xd)
	SIGALRM   = Signal(0xe)
	SIGTERM   = Signal(0xf)
	SIGURG    = Signal(0x10)
	SIGSTOP   = Signal(0x11)
	SIGTSTP   = Signal(0x12)
	SIGCONT   = Signal(0x13)
	SIGCHLD   = Signal(0x14)
	SIGTTIN   = Signal(0x15)
	SIGTTOU   = Signal(0x16)
	SIGIO     = Signal(0x17)
	SIGXCPU   = Signal(0x18)
	SIGXFSZ   = Signal(0x19)
	SIGVTALRM = Signal(0x1a)
	SIGPROF   = Signal(0x1b)
	SIGWINCH  = Signal(0x1c)
	SIGINFO   = Signal(0x1d)
	SIGUSR1   = Signal(0x1e)
	SIGUSR2   = Signal(0x1f)
	SIGLOST   = Signal(0x20)
)

// Error table indexed by (errno - 0x40000000).
var errors = [...]string{
	1:   "operation not permitted",
	2:   "no such file or directory",
	3:   "no such process",
	4:   "interrupted system call",
	5:   "input/output error",
	6:   "no such device or address",
	7:   "argument list too long",
	8:   "exec format error",
	9:   "bad file descriptor",
	10:  "no child processes",
	11:  "resource deadlock avoided",
	12:  "cannot allocate memory",
	13:  "permission denied",
	14:  "bad address",
	15:  "block device required",
	16:  "device or resource busy",
	17:  "file exists",
	18:  "invalid cross-device link",
	19:  "no such device",
	20:  "not a directory",
	21:  "is a directory",
	22:  "invalid argument",
	23:  "too many open files in system",
	24:  "too many open files",
	25:  "inappropriate ioctl for device",
	26:  "text file busy",
	27:  "file too large",
	28:  "no space left on device",
	29:  "illegal seek",
	30:  "read-only file system",
	31:  "too many links",
	32:  "broken pipe",
	33:  "numerical argument out of domain",
	34:  "numerical result out of range",
	35:  "resource temporarily unavailable",
	36:  "operation now in progress",
	37:  "operation already in progress",
	38:  "socket operation on non-socket",
	39:  "destination address required",
	40:  "message too long",
	41:  "protocol wrong type for socket",
	42:  "protocol not available",
	43:  "protocol not supported",
	44:  "socket type not supported",
	45:  "operation not supported",
	46:  "protocol family not supported",
	47:  "address family not supported by protocol",
	48:  "address already in use",
	49:  "cannot assign requested address",
	50:  "network is down",
	51:  "network is unreachable",
	52:  "network dropped connection on reset",
	53:  "software caused connection abort",
	54:  "connection reset by peer",
	55:  "no buffer space available",
	56:  "transport endpoint is already connected",
	57:  "transport endpoint is not connected",
	58:  "cannot send after transport endpoint shutdown",
	59:  "too many references: cannot splice",
	60:  "connection timed out",
	61:  "connection refused",
	62:  "too many levels of symbolic links",
	63:  "file name too long",
	64:  "host is down",
	65:  "no route to host",
	66:  "directory not empty",
	67:  "too many processes",
	68:  "too many users",
	69:  "disk quota exceeded",
	70:  "stale file handle",
	71:  "object is remote",
	72:  "RPC struct is bad",
	73:  "RPC version wrong",
	74:  "RPC program not available",
	75:  "RPC program version wrong",
	76:  "RPC bad procedure for program",
	77:  "no locks available",
	78:  "function not implemented",
	79:  "inappropriate file type or format",
	80:  "authentication error",
	81:  "need authenticator",
	83:  "cannot exec a shared library directly",
	100: "inappropriate operation for background process",
	101: "translator died",
	103: "you really blew it this time",
	104: "computer bought the farm",
	105: "gratuitous error",
	106: "invalid or incomplete multibyte or wide character",
	107: "bad message",
	108: "identifier removed",
	109: "multihop attempted",
	110: "no data available",
	111: "link has been severed",
	112: "no message of desired type",
	113: "out of streams resources",
	114: "device not a stream",
	115: "value too large for defined data type",
	116: "protocol error",
	117: "timer expired",
	118: "not supported",
	119: "operation canceled",
	120: "owner died",
	121: "state not recoverable",
}

// Signal table.
var signals = [...]string{
	1:  "hangup",
	2:  "interrupt",
	3:  "quit",
	4:  "illegal instruction",
	5:  "trace/breakpoint trap",
	6:  "aborted",
	7:  "EMT trap",
	8:  "floating point exception",
	9:  "killed",
	10: "bus error",
	11: "segmentation fault",
	12: "bad system call",
	13: "broken pipe",
	14: "alarm clock",
	15: "terminated",
	16: "urgent I/O condition",
	17: "stopped (signal)",
	18: "stopped",
	19: "continued",
	20: "child exited",
	21: "stopped (tty input)",
	22: "stopped (tty output)",
	23: "I/O possible",
	24: "CPU time limit exceeded",
	25: "file size limit exceeded",
	26: "virtual timer expired",
	27: "profiling timer expired",
	28: "window changed",
	29: "information request",
	30: "user defined signal 1",
	31: "user defined signal 2",
	32: "resource lost",
}
