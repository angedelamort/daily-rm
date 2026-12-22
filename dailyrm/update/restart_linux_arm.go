//go:build linux && arm

package update

import (
	"os"
	"syscall"
)

func Restart(path string) error {
	return syscall.Exec(path, os.Args, os.Environ())
}
