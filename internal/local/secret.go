// Package local manages the checkout's private development credentials.
package local

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Setup never overwrites a password bound to an existing volume.
func Setup(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return errors.New("expected a private secrets directory")
	}
	if err := restrict(dir, os.ModeDir|0700); err != nil {
		return err
	}
	for _, name := range []string{"control_token", "postgres_password", "database_password", "redis_password", "kafka_password", "search_password"} {
		// Non-root container users must be able to read individual bind mounts.
		mode := os.FileMode(0644)
		if name == "control_token" {
			mode = 0600
		}
		path := filepath.Join(dir, name)
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if err == nil {
			var raw [32]byte
			rand.Read(raw[:])
			_, err = file.WriteString(hex.EncodeToString(raw[:]))
			closeErr := file.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
		} else if !errors.Is(err, os.ErrExist) {
			return err
		}
		if _, err := Read(dir, name); err != nil {
			return err
		}
		if err := restrict(path, mode); err != nil {
			return err
		}
	}
	return nil
}

func Read(dir, name string) (string, error) {
	path := filepath.Join(dir, name)
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() != 64 {
		return "", fmt.Errorf("invalid %s", name)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if _, err := hex.DecodeString(string(data)); err != nil || len(data) != 64 {
		return "", fmt.Errorf("invalid %s", name)
	}
	return string(data), nil
}
