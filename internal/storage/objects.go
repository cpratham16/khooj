// Package storage publishes immutable, content-addressed gzip objects.
package storage

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

type Object struct {
	Path   string
	Digest [sha256.Size]byte
}

// Put accepts no caller-supplied filenames. Verify existing bytes before
// reuse so a collision or damaged object cannot become a new reference.
func Put(root *os.Root, data []byte) (Object, error) {
	obj := Object{Digest: sha256.Sum256(data)}
	obj.Path = fmt.Sprintf("%x.gz", obj.Digest)
	old, err := root.Open(obj.Path)
	if err == nil {
		defer old.Close()
		z, err := gzip.NewReader(old)
		if err != nil {
			return Object{}, err
		}
		defer z.Close()
		prior, err := io.ReadAll(io.LimitReader(z, int64(len(data))+1))
		if err != nil {
			return Object{}, err
		}
		if !bytes.Equal(data, prior) {
			return Object{}, errors.New("object content mismatch")
		}
		return obj, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return Object{}, err
	}
	name := ".tmp-" + rand.Text()
	f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return Object{}, err
	}
	defer root.Remove(name)
	z := gzip.NewWriter(f)
	_, writeErr := z.Write(data)
	if err := errors.Join(writeErr, z.Close(), f.Sync(), f.Close()); err != nil {
		return Object{}, err
	}
	if err := root.Rename(name, obj.Path); err != nil {
		return Object{}, err
	}
	return obj, nil
}
