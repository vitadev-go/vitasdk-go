//go:build vita

package io

import (
	"errors"
	stdlibio "io"
	"unsafe"
)

var ErrClosed = errors.New("vita io: file is closed")

// Error is a negative Vita I/O error code returned by the system.
type Error int32

func (err Error) Error() string { return "vita I/O error" }

// Code returns the underlying Vita error code.
func (err Error) Code() int32 { return int32(err) }

// File is an open Vita file descriptor. It implements io.Reader, io.Writer,
// io.Seeker, and io.Closer.
type File struct {
	fd     UID
	closed bool
}

var (
	_ stdlibio.Reader = (*File)(nil)
	_ stdlibio.Writer = (*File)(nil)
	_ stdlibio.Seeker = (*File)(nil)
	_ stdlibio.Closer = (*File)(nil)
)

// OpenFile opens a Vita path and returns a file that implements Go's I/O
// interfaces. The path must be NUL-terminated.
func OpenFile(path *byte, flags int32, mode Mode) (*File, error) {
	fd := Open(path, flags, mode)
	if fd < 0 {
		return nil, Error(fd)
	}
	return &File{fd: fd}, nil
}

// FD returns the underlying Vita file descriptor.
func (file *File) FD() UID { return file.fd }

func (file *File) Read(buffer []byte) (int, error) {
	if file.closed {
		return 0, ErrClosed
	}
	if len(buffer) == 0 {
		return 0, nil
	}
	n := Read(file.fd, unsafe.Pointer(&buffer[0]), Size(len(buffer)))
	if n < 0 {
		return 0, Error(n)
	}
	if n == 0 {
		return 0, stdlibio.EOF
	}
	return int(n), nil
}

func (file *File) Write(buffer []byte) (int, error) {
	if file.closed {
		return 0, ErrClosed
	}
	if len(buffer) == 0 {
		return 0, nil
	}
	n := Write(file.fd, unsafe.Pointer(&buffer[0]), Size(len(buffer)))
	if n < 0 {
		return 0, Error(n)
	}
	if int(n) < len(buffer) {
		return int(n), stdlibio.ErrShortWrite
	}
	return int(n), nil
}

func (file *File) Seek(offset int64, whence int) (int64, error) {
	if file.closed {
		return 0, ErrClosed
	}
	vitaWhence := int32(-1)
	switch whence {
	case stdlibio.SeekStart:
		vitaWhence = SeekSet
	case stdlibio.SeekCurrent:
		vitaWhence = SeekCurrent
	case stdlibio.SeekEnd:
		vitaWhence = SeekEnd
	default:
		return 0, errors.New("vita io: invalid seek mode")
	}
	position := Lseek(file.fd, Offset(offset), vitaWhence)
	if position < 0 {
		return 0, Error(position)
	}
	return int64(position), nil
}

func (file *File) Close() error {
	if file.closed {
		return ErrClosed
	}
	file.closed = true
	if result := Close(file.fd); result < 0 {
		return Error(result)
	}
	return nil
}
