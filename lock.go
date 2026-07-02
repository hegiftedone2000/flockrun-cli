package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
)

var ErrLockTimeout = errors.New("timed out waiting for lock")

type FileLock struct {
	path string
	file *os.File
}

func AcquireLock(path string, timeout time.Duration) (*FileLock, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open lock file: %w", err)
	}
	lock := &FileLock{path: path, file: file}
	if err := lock.tryAcquire(timeout); err != nil {
		file.Close()
		return nil, err
	}
	return lock, nil
}

func (l *FileLock) tryAcquire(timeout time.Duration) error {
	var deadline time.Time
	if timeout > 0 {
		deadline = time.Now().Add(timeout)
	}
	for {
		err := syscall.Flock(int(l.file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return nil
		}
		if err != syscall.EWOULDBLOCK && err != syscall.EAGAIN {
			return fmt.Errorf("flock %s: %w", l.path, err)
		}
		if timeout > 0 && time.Now().After(deadline) {
			return fmt.Errorf("%w: %s", ErrLockTimeout, l.path)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func (l *FileLock) Release() error {
	if l.file == nil {
		return nil
	}
	unlockErr := syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	closeErr := l.file.Close()
	l.file = nil
	if unlockErr != nil {
		return fmt.Errorf("unlock %s: %w", l.path, unlockErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close lock file: %w", closeErr)
	}
	return nil
}
