//go:build linux || darwin

package unix

import (
	"errors"
	"os"
)

func CatalogMode(path string) (os.FileMode, error) {
	st, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0600, nil
	}
	if err != nil {
		return 0, err
	}
	return st.Mode().Perm(), nil
}
func Publish(staged, destination string) error { return os.Rename(staged, destination) }
