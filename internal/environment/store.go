package environment

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Store struct {
	Path     string
	Values   map[string]string
	snapshot []byte
	exists   bool
}

func readStore(path string) ([]byte, bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !info.Mode().IsRegular() {
		return nil, false, fmt.Errorf("%s must be a regular file", path)
	}
	data, err := os.ReadFile(path)
	return data, true, err
}

func (s *Store) Load() error {
	data, exists, err := readStore(s.Path)
	if err != nil {
		return err
	}
	values := map[string]string{}
	if exists {
		if err := json.Unmarshal(data, &values); err != nil {
			return fmt.Errorf("%s: %w", s.Path, err)
		}
		if values == nil {
			return fmt.Errorf("%s: expected a JSON object of variable names and string values", s.Path)
		}
	}
	for name, value := range values {
		if err := Validate(name, value); err != nil {
			return fmt.Errorf("%s: invalid variable %q: %w", s.Path, name, err)
		}
	}
	s.Values, s.snapshot, s.exists = values, data, exists
	return nil
}

func (s *Store) Save(values map[string]string) error {
	for name, value := range values {
		if err := Validate(name, value); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0700); err != nil {
		return err
	}
	// An exclusive lock directory serializes cfgm writers. External edits are
	// detected by the snapshot comparison before publishing the staged file.
	lock := s.Path + ".lock"
	if err := os.Mkdir(lock, 0700); err != nil {
		return fmt.Errorf("cannot lock %s (another cfgm writer may be active): %w", s.Path, err)
	}
	defer os.Remove(lock)
	current, exists, err := readStore(s.Path)
	if err != nil {
		return err
	}
	if exists != s.exists || !bytes.Equal(current, s.snapshot) {
		return fmt.Errorf("%s changed on disk; press r to reload before saving", s.Path)
	}
	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(s.Path), ".environment-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), s.Path); err != nil {
		return err
	}
	s.Values, s.snapshot, s.exists = values, data, true
	return nil
}
