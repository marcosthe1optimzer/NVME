package platform

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type TempFile struct {
	Name                string
	Size, Modified      int64
	Held                bool
	Source, Destination string
	Days                int
}
type TempReport struct {
	Files                    []TempFile
	Scanned, Skipped, Recent int
	Roots                    []string
	Issues                   []string
}

func localFolder(path string) error {
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) || len(filepath.VolumeName(path)) != 2 {
		return errors.New("requires a local drive")
	}
	for {
		attr, e := windows.GetFileAttributes(ptr(path))
		if e != nil {
			return e
		}
		if attr&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || attr&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
			return errors.New("requires ordinary local folders")
		}
		parent := filepath.Dir(path)
		if parent == path {
			return nil
		}
		path = parent
	}
}

func temporary(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".tmp", ".temp", ".log", ".dmp", ".etl", ".cache":
		return true
	}
	return false
}
func eligible(base, name string, held bool, days int) (TempFile, bool) {
	if !filepath.IsLocal(name) || filepath.Clean(name) != name || strings.ContainsAny(name, ":/") || !temporary(name) {
		return TempFile{}, false
	}
	path := filepath.Join(base, name)
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || (!held && time.Since(info.ModTime()) < time.Duration(days)*24*time.Hour) {
		return TempFile{}, false
	}
	a, e := windows.GetFileAttributes(ptr(path))
	if e != nil || a&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_SYSTEM|windows.FILE_ATTRIBUTE_OFFLINE) != 0 {
		return TempFile{}, false
	}
	return TempFile{Name: name, Size: info.Size(), Modified: info.ModTime().UnixNano(), Held: held, Days: days}, true
}
func (r *TempReport) scan(from, to string, days int, held bool) error {
	base := from
	if held {
		base = to
	}
	if err := localFolder(base); err != nil {
		if held && os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var walk func(string, int) error
	walk = func(sub string, depth int) error {
		path := filepath.Join(base, sub)
		entries, e := os.ReadDir(path)
		if e != nil {
			return e
		}
		for _, entry := range entries {
			name := filepath.Join(sub, entry.Name())
			if entry.IsDir() {
				if depth >= 16 || strings.EqualFold(filepath.Join(base, name), to) && !held || localFolder(filepath.Join(base, name)) != nil {
					r.Skipped++
					continue
				}
				if walk(name, depth+1) != nil {
					r.Skipped++
				}
				continue
			}
			if !held {
				r.Scanned++
			}
			if !temporary(name) {
				continue
			}
			file, ok := eligible(base, name, held, days)
			if !ok {
				if !held {
					if i, e := entry.Info(); e == nil && time.Since(i.ModTime()) < time.Duration(days)*24*time.Hour {
						r.Recent++
						continue
					}
				}
				r.Skipped++
				continue
			}
			file.Source = from
			file.Destination = to
			r.Files = append(r.Files, file)
		}
		return nil
	}
	return walk("", 0)
}
func ReadTemps(from, to string) ([]TempFile, error) {
	var report TempReport
	for _, held := range []bool{true, false} {
		if e := report.scan(from, to, 7, held); e != nil {
			return nil, e
		}
	}
	return report.Files, nil
}
func ScanTemps(dir string, days int) TempReport {
	var r TempReport
	if days != 1 && days != 7 && days != 30 {
		days = 7
	}
	home := filepath.Join(filepath.Dir(dir), "Temp")
	for j, root := range []string{home, filepath.Clean(os.TempDir())} {
		to := filepath.Join(dir, "Quarantine")
		if j == 1 {
			lower := strings.ToLower(root)
			if strings.EqualFold(home, root) || strings.HasPrefix(lower, strings.ToLower(home)+"\\") {
				continue
			}
			// Do not scan arbitrary redirected system or user directories as Temp.
			leaf := filepath.Base(lower)
			if (leaf != "temp" && leaf != "tmp" && !strings.HasSuffix(leaf, "-temp") && !strings.HasSuffix(leaf, "-tmp")) || !filepath.IsAbs(root) || len(filepath.VolumeName(root)) != 2 || windows.GetDriveType(ptr(filepath.VolumeName(root)+"\\")) != windows.DRIVE_FIXED || strings.HasPrefix(strings.ToLower(dir)+"\\", lower+"\\") || strings.HasPrefix(lower+"\\", strings.ToLower(dir)+"\\") {
				r.Issues = append(r.Issues, "Redirected Temp folder could not be safely identified.")
				continue
			}
			tag := sha256.Sum256([]byte(lower))
			to = filepath.Join(dir, fmt.Sprintf("Redirected-%x", tag[:8]))
		}
		r.Roots = append(r.Roots, root)
		for _, held := range []bool{true, false} {
			if e := r.scan(root, to, days, held); e != nil {
				r.Issues = append(r.Issues, e.Error())
			}
		}
	}
	return r
}

// Create only missing ordinary subdirectories, checking each parent.
func ensureDirectory(root, relative string) error {
	if err := localFolder(root); err != nil {
		return err
	}
	if relative == "." {
		return nil
	}
	if !filepath.IsLocal(relative) {
		return errors.New("unsafe directory")
	}
	for _, part := range strings.Split(relative, "\\") {
		root = filepath.Join(root, part)
		if err := os.Mkdir(root, 0700); err != nil && !os.IsExist(err) {
			return err
		}
		if err := localFolder(root); err != nil {
			return err
		}
	}
	return nil
}
func MoveTemp(from, to string, f TempFile) error {
	if Elevated {
		return errors.New("reopen as a standard user")
	}
	if f.Source != from || f.Destination != to || !filepath.IsLocal(f.Name) || !strings.EqualFold(filepath.VolumeName(from), filepath.VolumeName(to)) {
		return errors.New("source or destination changed, or on different volumes")
	}
	if f.Days != 1 && f.Days != 7 && f.Days != 30 {
		return errors.New("invalid file age")
	}
	if f.Held {
		from, to = to, from
	}
	if err := localFolder(filepath.Dir(filepath.Join(from, f.Name))); err != nil {
		return err
	}
	current, ok := eligible(from, f.Name, f.Held, f.Days)
	if !ok || current.Size != f.Size || current.Modified != f.Modified {
		return errors.New("file changed or missing • scan again")
	}
	if err := ensureDirectory(filepath.Dir(to), filepath.Join(filepath.Base(to), filepath.Dir(f.Name))); err != nil {
		return err
	}
	if e := windows.MoveFileEx(ptr(filepath.Join(from, f.Name)), ptr(filepath.Join(to, f.Name)), windows.MOVEFILE_WRITE_THROUGH); e != nil {
		return fmt.Errorf("move refused • %w", e)
	}
	current, ok = eligible(to, f.Name, true, f.Days)
	if !ok || current.Size != f.Size || current.Modified != f.Modified {
		return errors.New("move could not be verified • inspect both folders")
	}
	return nil
}
