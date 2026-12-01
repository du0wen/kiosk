package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	stateDir  = ".kiosk"
	stateFile = "pages.json"
)

type PageMapping struct {
	ID      string `json:"id"`
	URL     string `json:"url"`
	OrgID   string `json:"orgId,omitempty"`
	OrgSlug string `json:"orgSlug,omitempty"`
}

type State struct {
	Version int                    `json:"version"`
	Pages   map[string]PageMapping `json:"pages"`
}

func FindProjectRoot(start string) string {
	abs, err := filepath.Abs(start)
	if err != nil {
		return start
	}
	cur := abs
	for {
		if info, sErr := os.Stat(filepath.Join(cur, stateDir)); sErr == nil && info.IsDir() {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return abs
		}
		cur = parent
	}
}

func MappingKey(root, file string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	absFile, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	if realRoot, rErr := filepath.EvalSymlinks(absRoot); rErr == nil {
		absRoot = realRoot
	}
	if realFile, rErr := filepath.EvalSymlinks(absFile); rErr == nil {
		absFile = realFile
	}
	rel, err := filepath.Rel(absRoot, absFile)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("file is outside project root")
	}
	return filepath.ToSlash(rel), nil
}

func ReadState(root string) State {
	p := filepath.Join(root, stateDir, stateFile)
	raw, err := os.ReadFile(p)
	if err != nil {
		return State{Version: 1, Pages: map[string]PageMapping{}}
	}
	var st State
	if err := json.Unmarshal(raw, &st); err != nil || st.Pages == nil {
		return State{Version: 1, Pages: map[string]PageMapping{}}
	}
	if st.Version == 0 {
		st.Version = 1
	}
	return st
}

func WriteMapping(root, key string, entry PageMapping) error {
	st := ReadState(root)
	st.Pages[key] = entry
	dir := filepath.Join(root, stateDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, stateFile), append(b, '\n'), 0o644)
}

func ResolveIdentity(root, file, explicitID string, forceNew bool) (id string, isUpdate bool) {
	if explicitID != "" {
		return explicitID, true
	}
	if forceNew {
		return "", false
	}
	key, err := MappingKey(root, file)
	if err != nil {
		return "", false
	}
	if mapped, ok := ReadState(root).Pages[key]; ok && mapped.ID != "" {
		return mapped.ID, true
	}
	return "", false
}
