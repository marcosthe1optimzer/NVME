package bench

import (
	"errors"
	"nvme/internal/engine"
	"os"
	"path/filepath"
	"reflect"
)

var ErrChanged = errors.New("benchmark history changed during import. Reopen NVME to reload it")

func runPath(dir string) (string, error) {
	if dir == "" {
		return "", errors.New("local NVME storage is unavailable")
	}
	return filepath.Join(dir, "runs.json"), nil
}

// A failed read never changes or moves the original file.
func LoadRuns(dir string) ([]Run, error) {
	p, e := runPath(dir)
	if e != nil {
		return nil, e
	}
	info, e := os.Lstat(p)
	if errors.Is(e, os.ErrNotExist) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("expected runs.json to be a regular file")
	}
	raw, e := os.ReadFile(p)
	if e != nil {
		return nil, e
	}
	var list []Run
	if e = engine.Decode(raw, &list); e != nil {
		return nil, e
	}
	if list == nil {
		return nil, errors.New("invalid benchmark list")
	}
	for _, r := range list {
		if r.N <= 0 || r.Duration <= 0 || r.Cap < 0 || r.Missed < 0 || r.Missed > r.N ||
			r.StrictMissed != nil && (*r.StrictMissed < r.Missed || *r.StrictMissed > r.N) ||
			(r.Group != "A" && r.Group != "B" && r.Group != "Warm-up") {
			return nil, errors.New("invalid saved benchmark run")
		}
	}
	return list, nil
}

// Re-read after parsing the CSV. A long capture must not replace a newer list.
func SaveRun(dir string, expected []Run, r Run) error {
	current, e := LoadRuns(dir)
	if e != nil {
		return e
	}
	if !reflect.DeepEqual(current, expected) {
		return ErrChanged
	}
	p, e := runPath(dir)
	if e != nil {
		return e
	}
	return engine.Save(p, append(current, r))
}

// ArchiveRuns is called only after explicit confirmation. A private folder
// per archive prevents two operations in the same second from colliding.
func ArchiveRuns(dir string) (string, error) {
	p, e := runPath(dir)
	if e != nil {
		return "", e
	}
	info, e := os.Lstat(p)
	if errors.Is(e, os.ErrNotExist) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("cannot archive a directory or link")
	}
	dst, e := os.MkdirTemp(dir, "runs-archive-")
	if e != nil {
		return "", e
	}
	file := filepath.Join(dst, "runs.json")
	if e = os.Rename(p, file); e != nil {
		_ = os.Remove(dst)
		return "", e
	}
	return file, nil
}
