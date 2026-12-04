package utils

import (
	"io"
	"os"
	"path/filepath"
)

func Dump(source string, offset, size int64, filename string) error {
	dir := filepath.Dir(filename)

	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}

	src, err := os.Open(source)
	if err != nil {
		return err
	}
	defer src.Close()

	if _, err := src.Seek(offset, io.SeekStart); err != nil {
		return err
	}

	dst, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.CopyN(dst, src, size)
	return nil
}
