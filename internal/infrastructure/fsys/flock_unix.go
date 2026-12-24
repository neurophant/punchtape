// SPDX-License-Identifier: MIT

//go:build linux || darwin

package fsys

import (
	"fmt"
	"os"
	"syscall"

	"github.com/neurophant/punchtape/internal/ports"
)

// Flock — an exclusive lock on the file at the path, created when
// absent: the call blocks until the lock is held, the release
// closure drops it by closing the descriptor — the kernel drops it
// just the same when the holder dies. Local filesystems only: the
// network ones carry no such promise. A held lock is named on the
// progress stream before the wait. The open's own error is the
// take's only refusal: a blocking flock over a successfully opened
// regular file carries no failure on the supported platforms —
// measured, the kill of a group rides the same discipline.
func (OS) Flock(path string) (func() error, error) {
	// #nosec G304 — the path is the machine's own: the zone's lock file.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	// The non-blocking probe names a held lock before the wait; a
	// probe refused for any other reason reads as held all the same —
	// the blocking take below meets the platform's own failure.
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		fmt.Fprintln(ports.ProgressBind, "punchtape: another run holds the zone's lock — waiting for it to end")
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
	}
	return func() error { return f.Close() }, nil
}
