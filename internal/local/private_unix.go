//go:build !windows

package local

import "os"

func restrict(path string, mode os.FileMode) error {
	return os.Chmod(path, mode.Perm())
}
