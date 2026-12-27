package internal

import (
	"fmt"
	"io"
	"io/fs"

	"github.com/spf13/afero"
)

func Copy(src, dest afero.Fs) error {
	return afero.Walk(src, ".",
		func(path string, info fs.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if path == "." {
				return nil // Skip root
			}
			if info.IsDir() {
				return dest.Mkdir(path, info.Mode())
			}

			return copyFile(src, dest, path)
		},
	)
}

// copyFile avoids afero.WriteReader, which drops the error from dest.Create.
func copyFile(src, dest afero.Fs, path string) error {
	r, err := src.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer r.Close()

	w, err := dest.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer w.Close()

	if _, err := io.Copy(w, r); err != nil {
		return fmt.Errorf("copy %s: %w", path, err)
	}

	return w.Close()
}
