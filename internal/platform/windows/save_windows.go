package windows

import (
	"os"

	"golang.org/x/sys/windows"
)

func CatalogMode(string) (os.FileMode, error) { return 0600, nil }
func Publish(staged, destination string) error {
	src, err := windows.UTF16PtrFromString(staged)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(src, dst, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
}
