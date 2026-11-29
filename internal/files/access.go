// Package files contains read-only managed-file operations and explicit editor invocation.
package files

import (
	"errors"
	"os"
	"path/filepath"
)

type Status string

const (
	Available    Status = "available"
	Missing      Status = "missing"
	Inaccessible Status = "inaccessible"
	InvalidLink  Status = "broken or cyclic link"
	NonRegular   Status = "not a regular file"
)

type Access struct {
	Target string
	Status Status
	Err    error
}

func Inspect(path string) Access {
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return accessError(err, InvalidLink)
	}
	st, err := os.Stat(target)
	if err != nil {
		return accessError(err, Inaccessible)
	}
	if !st.Mode().IsRegular() {
		return Access{Target: target, Status: NonRegular}
	}
	f, err := os.Open(target)
	if err != nil {
		return accessError(err, Inaccessible)
	}
	defer f.Close()
	return Access{Target: target, Status: Available}
}
func accessError(err error, fallback Status) Access {
	status := fallback
	if errors.Is(err, os.ErrNotExist) {
		status = Missing
	} else if errors.Is(err, os.ErrPermission) {
		status = Inaccessible
	}
	return Access{Status: status, Err: err}
}
