"use strict"
const host = native("host")(), heap = native("heap"), now = native("now"), tmpdir = native("tmpdir")
const windows = host.platform === "win32"
const errno = { E2BIG: 7, EACCES: 13, EAGAIN: 11, EBADF: 9, EBUSY: 16, EEXIST: 17, EINVAL: 22, EIO: 5, EISDIR: 21, EMFILE: 24, ENOENT: 2, ENOMEM: 12, ENOSPC: 28, ENOTDIR: 20, EPERM: 1, EPIPE: 32, EROFS: 30, EXDEV: 18 }
const signals = { SIGHUP: 1, SIGINT: 2, SIGQUIT: 3, SIGILL: 4, SIGTRAP: 5, SIGABRT: 6, SIGFPE: 8, SIGKILL: 9, SIGSEGV: 11, SIGPIPE: 13, SIGALRM: 14, SIGTERM: 15 }

module.exports = {
	EOL: windows ? "\r\n" : "\n",
	devNull: windows ? "\\\\.\\nul" : "/dev/null",
	platform: () => host.platform,
	arch: () => host.arch,
	machine: () => ({ x64: "x86_64", arm64: "arm64" })[host.arch] ?? host.arch,
	type: () => ({ darwin: "Darwin", linux: "Linux", win32: "Windows_NT" })[host.platform] ?? host.platform,
	release: () => "0.0.0",
	version: () => "",
	endianness: () => "LE",
	hostname: () => host.hostname,
	homedir: () => host.homedir,
	tmpdir: () => tmpdir(),
	userInfo: () => ({ uid: -1, gid: -1, username: host.username, homedir: host.homedir, shell: null }),
	cpus: () => Array.from({ length: host.cpus }, () => ({ model: "", speed: 0, times: { user: 0, nice: 0, sys: 0, idle: 0, irq: 0 } })),
	availableParallelism: () => host.cpus,
	// the memory this app's JS may use, not the machine's
	totalmem: () => heap()[1],
	freemem: () => { const [used, limit] = heap(); return Math.max(0, limit - used) },
	uptime: () => now() / 1e3,
	loadavg: () => [0, 0, 0],
	networkInterfaces: () => ({}),
	getPriority: () => 0,
	setPriority() {},
	constants: { errno, signals, priority: { PRIORITY_LOW: 19, PRIORITY_BELOW_NORMAL: 10, PRIORITY_NORMAL: 0, PRIORITY_ABOVE_NORMAL: -7, PRIORITY_HIGH: -14, PRIORITY_HIGHEST: -20 }, UV_UDP_REUSEADDR: 4 },
}
