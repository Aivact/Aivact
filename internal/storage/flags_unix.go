//go:build unix

package storage

import "golang.org/x/sys/unix"

const safeFlags = unix.O_NOFOLLOW | unix.O_NONBLOCK
