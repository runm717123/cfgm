package catalog

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"

	"cfgm/internal/platform"
)

// Save builds a separate proposal. Neither receiver nor its snapshot changes on failure.
func (d *Document) Save(oldID string, entry *Entry) (*Document, error) {
	fail := func(err error) (*Document, error) { return nil, fmt.Errorf("save %s: %w", d.Path, err) }
	if d.Err != nil {
		return fail(fmt.Errorf("repair the catalog document first: %w", d.Err))
	}
	if entry != nil {
		if err := Validate(*entry); err != nil {
			return fail(err)
		}
	}
	proposed := parse(d.Path, d.Raw)
	if len(proposed.Node.Content) == 0 {
		if err := yaml.Unmarshal([]byte("applications: []\n"), &proposed.Node); err != nil {
			return fail(err)
		}
	}
	apps, err := applicationList(proposed.Node.Content[0])
	if err != nil {
		return fail(err)
	}
	if nodeField(proposed.Node.Content[0], "applications") == nil {
		proposed.Node.Content[0].Content = append(proposed.Node.Content[0].Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "applications"}, apps)
	}
	index := -1
	for i, n := range apps.Content {
		id := field(n, "id")
		if oldID != "" && id == oldID {
			index = i
		}
		if entry != nil && entry.ID == id && id != oldID {
			return fail(fmt.Errorf("ID %q already exists", id))
		}
	}
	if oldID != "" && index < 0 {
		return fail(fmt.Errorf("entry %q no longer exists", oldID))
	}
	if entry == nil {
		if index < 0 {
			return fail(fmt.Errorf("no entry selected"))
		}
		apps.Content = append(apps.Content[:index], apps.Content[index+1:]...)
	} else {
		copyEntry := *entry

		var node yaml.Node
		if err := node.Encode(copyEntry); err != nil {
			return fail(err)
		}
		if index >= 0 {
			apps.Content[index] = &node
		} else {
			apps.Content = append(apps.Content, &node)
		}
	}
	raw, err := yaml.Marshal(&proposed.Node)
	if err != nil {
		return fail(err)
	}
	next := parse(d.Path, raw)
	if next.Err != nil {
		return fail(next.Err)
	}
	if err = d.unchanged(); err != nil {
		return fail(err)
	}
	if err = os.MkdirAll(filepath.Dir(d.Path), 0700); err != nil {
		return fail(err)
	}
	mode, err := platform.CatalogMode(d.Path)
	if err != nil {
		return fail(err)
	}
	staged, err := os.CreateTemp(filepath.Dir(d.Path), ".cfgm-*")
	if err != nil {
		return fail(err)
	}
	stagedPath := staged.Name()
	defer os.Remove(stagedPath)
	if err = staged.Chmod(mode); err == nil {
		_, err = staged.Write(raw)
	}
	if err == nil {
		err = staged.Sync()
	}
	closeErr := staged.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return fail(err)
	}
	if err = d.unchanged(); err != nil {
		return fail(err)
	}
	if err = platform.Publish(stagedPath, d.Path); err != nil {
		return fail(err)
	}
	return next, nil
}
func (d *Document) unchanged() error {
	raw, err := os.ReadFile(d.Path)
	if d.Missing && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("catalog changed or is unreadable; reload with r or Ctrl+O before editing: %w", err)
	}
	if d.Missing || !bytes.Equal(raw, d.Raw) {
		return fmt.Errorf("catalog changed on disk; reload with r or Ctrl+O before editing")
	}
	return nil
}
