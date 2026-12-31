//go:build ps2

package rand

import "internal/syscall/unix"

func init() {
	Reader = &reader{}
}

// reader reads from the PS2's generator in internal/syscall/unix.
type reader struct{}

func (r *reader) Read(b []byte) (int, error) {
	return unix.GetRandom(b, 0)
}
