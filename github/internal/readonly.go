package internal

import (
	"os"
	"syscall"

	"github.com/spf13/afero"
)

// ReadOnlyFs rejects every write. Embedders supply Open, OpenFile and Stat.
type ReadOnlyFs struct{ afero.ReadOnlyFs }

// MkdirAll implements afero.Fs. The embedded afero.ReadOnlyFs has no source to stat.
func (ReadOnlyFs) MkdirAll(string, os.FileMode) error {
	return syscall.EPERM
}

type ReadOnlyFile struct{}

// Sync implements afero.File.
func (ReadOnlyFile) Sync() error {
	return nil
}

// Truncate implements afero.File.
func (ReadOnlyFile) Truncate(int64) error {
	return syscall.EROFS
}

// Write implements afero.File.
func (ReadOnlyFile) Write([]byte) (n int, err error) {
	return 0, syscall.EROFS
}

// WriteAt implements afero.File.
func (ReadOnlyFile) WriteAt([]byte, int64) (n int, err error) {
	return 0, syscall.EROFS
}

// WriteString implements afero.File.
func (ReadOnlyFile) WriteString(string) (ret int, err error) {
	return 0, syscall.EROFS
}
