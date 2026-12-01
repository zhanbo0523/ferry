package share

import (
	"database/sql"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/zhanbo0523/ferry/internal/store"
)

var (
	ErrShareNotSet = errors.New("share_not_set")
	ErrInvalidPath = errors.New("invalid_path")
	ErrInvalidName = errors.New("invalid_name")
	ErrNotDir      = errors.New("not_a_directory")
	ErrNotFile     = errors.New("not_a_file")
	ErrOutside     = errors.New("path_outside_share")
)

// Entry is one file or directory in a listing.
type Entry struct {
	Name    string    `json:"name"`
	IsDir   bool      `json:"isDir"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
}

// LocalDir is one folder shown in the host directory picker.
type LocalDir struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Service manages the shared root, path checks, listing, upload and download.
type Service struct {
	store *store.Store
}

func New(st *store.Store) *Service {
	return &Service{store: st}
}

// Root returns the configured share root, or empty if not set.
func (s *Service) Root() (string, error) {
	var p string
	err := s.store.DB.QueryRow(`SELECT share_path FROM settings WHERE id = 1`).Scan(&p)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return p, nil
}

// SetRoot stores an absolute directory path as the unique share root.
func (s *Service) SetRoot(p string) error {
	if !filepath.IsAbs(p) {
		return ErrInvalidPath
	}
	cleaned := filepath.Clean(p)
	info, err := os.Stat(cleaned)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return ErrNotDir
	}
	_, err = s.store.DB.Exec(`UPDATE settings SET share_path = ? WHERE id = 1`, cleaned)
	return err
}

// List returns the entries in a directory relative to the share root.
// rel empty means the root. Paths containing ".." or resolving outside the root are rejected.
func (s *Service) List(rel string) (string, []Entry, error) {
	display, err := cleanRel(rel)
	if err != nil {
		return "", nil, err
	}
	dir, err := s.resolve(display, true)
	if err != nil {
		return "", nil, err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", nil, err
	}
	if !info.IsDir() {
		return "", nil, ErrNotDir
	}
	rootReal, err := s.rootReal()
	if err != nil {
		return "", nil, err
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, err
	}
	out := make([]Entry, 0, len(ents))
	for _, e := range ents {
		full := filepath.Join(dir, e.Name())
		info, err := os.Lstat(full)
		if err != nil {
			continue
		}
		isDir := info.IsDir()
		size := info.Size()
		mod := info.ModTime()
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := filepath.EvalSymlinks(full)
			if err != nil || !isInside(rootReal, target) {
				// Do not follow symlinks that point outside the share root.
				isDir = false
			} else if tinfo, err := os.Stat(target); err == nil {
				isDir = tinfo.IsDir()
				size = tinfo.Size()
				mod = tinfo.ModTime()
			}
		}
		out = append(out, Entry{
			Name:    e.Name(),
			IsDir:   isDir,
			Size:    size,
			ModTime: mod.UTC(),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return display, out, nil
}

// OpenFile opens a file inside the share root for download. The caller must close the file.
func (s *Service) OpenFile(rel string) (*os.File, os.FileInfo, string, error) {
	display, err := cleanRel(rel)
	if err != nil {
		return nil, nil, "", err
	}
	abs, err := s.resolve(display, true)
	if err != nil {
		return nil, nil, "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, nil, "", err
	}
	if info.IsDir() {
		return nil, nil, "", ErrNotFile
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil, nil, "", err
	}
	return f, info, filepath.Base(abs), nil
}

// SaveUpload writes one uploaded file into a directory relative to the share root.
// The filename is stripped of any path; empty names or names containing / or \ are rejected.
func (s *Service) SaveUpload(relDir, filename string, r io.Reader) (string, string, error) {
	displayDir, err := cleanRel(relDir)
	if err != nil {
		return "", "", err
	}
	name, err := sanitizeUploadName(filename)
	if err != nil {
		return "", "", err
	}
	dir, err := s.resolve(displayDir, true)
	if err != nil {
		return "", "", err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", "", err
	}
	if !info.IsDir() {
		return "", "", ErrNotDir
	}
	dest := filepath.Join(dir, name)
	rootReal, err := s.rootReal()
	if err != nil {
		return "", "", err
	}
	if !isInside(rootReal, dest) {
		return "", "", ErrOutside
	}
	// If dest is a symlink, refuse to write through it when it would leave the root.
	if linfo, err := os.Lstat(dest); err == nil && linfo.Mode()&os.ModeSymlink != 0 {
		target, err := filepath.EvalSymlinks(dest)
		if err != nil || !isInside(rootReal, target) {
			return "", "", ErrOutside
		}
	}
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return "", "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return "", "", err
	}
	relPath := name
	if displayDir != "" {
		relPath = displayDir + "/" + name
	}
	return relPath, name, nil
}

// ListLocalDirs lists subdirectories of an absolute path for the host directory picker.
// An empty path starts at the user's home directory.
func ListLocalDirs(p string) (current, parent string, entries []LocalDir, err error) {
	if strings.TrimSpace(p) == "" {
		p, err = os.UserHomeDir()
		if err != nil {
			return "", "", nil, err
		}
	}
	if !filepath.IsAbs(p) {
		return "", "", nil, ErrInvalidPath
	}
	current = filepath.Clean(p)
	info, err := os.Stat(current)
	if err != nil {
		return "", "", nil, err
	}
	if !info.IsDir() {
		return "", "", nil, ErrNotDir
	}
	parent = filepath.Dir(current)
	if parent == current {
		parent = ""
	}
	ents, err := os.ReadDir(current)
	if err != nil {
		return "", "", nil, err
	}
	for _, e := range ents {
		full := filepath.Join(current, e.Name())
		info, err := os.Lstat(full)
		if err != nil {
			continue
		}
		isDir := info.IsDir()
		if info.Mode()&os.ModeSymlink != 0 {
			tinfo, err := os.Stat(full)
			if err != nil || !tinfo.IsDir() {
				continue
			}
			isDir = true
		}
		if !isDir {
			continue
		}
		entries = append(entries, LocalDir{Name: e.Name(), Path: full})
	}
	sort.Slice(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	if entries == nil {
		entries = []LocalDir{}
	}
	return current, parent, entries, nil
}

func sanitizeUploadName(name string) (string, error) {
	name = filepath.Base(name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return "", ErrInvalidName
	}
	if strings.ContainsAny(name, `/\`) || strings.Contains(name, "\x00") {
		return "", ErrInvalidName
	}
	return name, nil
}

// cleanRel normalizes a request path relative to the share root.
// Any ".." component is rejected before joining, as required by the security rules.
func cleanRel(rel string) (string, error) {
	if strings.Contains(rel, "\x00") {
		return "", ErrInvalidPath
	}
	rel = strings.TrimSpace(rel)
	rel = strings.ReplaceAll(rel, `\`, "/")
	if rel == "" || rel == "." {
		return "", nil
	}
	if strings.HasPrefix(rel, "/") || filepath.IsAbs(rel) {
		return "", ErrInvalidPath
	}
	for _, part := range strings.Split(rel, "/") {
		if part == ".." {
			return "", ErrInvalidPath
		}
	}
	cleaned := path.Clean("/" + rel)
	if cleaned == "/" {
		return "", nil
	}
	if strings.HasPrefix(cleaned, "/..") {
		return "", ErrInvalidPath
	}
	return strings.TrimPrefix(cleaned, "/"), nil
}

func (s *Service) rootReal() (string, error) {
	root, err := s.Root()
	if err != nil {
		return "", err
	}
	if root == "" {
		return "", ErrShareNotSet
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	return real, nil
}

func (s *Service) resolve(rel string, mustExist bool) (string, error) {
	rootReal, err := s.rootReal()
	if err != nil {
		return "", err
	}
	candidate := rootReal
	if rel != "" {
		candidate = filepath.Join(rootReal, filepath.FromSlash(rel))
	}
	return resolveInside(rootReal, candidate, mustExist)
}

func resolveInside(rootReal, candidate string, mustExist bool) (string, error) {
	candidate = filepath.Clean(candidate)
	if !isInside(rootReal, candidate) {
		return "", ErrOutside
	}
	info, err := os.Lstat(candidate)
	if err != nil {
		if os.IsNotExist(err) && !mustExist {
			parent, err := resolveInside(rootReal, filepath.Dir(candidate), true)
			if err != nil {
				return "", err
			}
			final := filepath.Join(parent, filepath.Base(candidate))
			if !isInside(rootReal, final) {
				return "", ErrOutside
			}
			return final, nil
		}
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		real, err := filepath.EvalSymlinks(candidate)
		if err != nil {
			return "", err
		}
		if !isInside(rootReal, real) {
			return "", ErrOutside
		}
		return real, nil
	}
	real, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", err
	}
	if !isInside(rootReal, real) {
		return "", ErrOutside
	}
	return real, nil
}

func isInside(parent, child string) bool {
	parent = filepath.Clean(parent)
	child = filepath.Clean(child)
	if parent == child {
		return true
	}
	sep := string(os.PathSeparator)
	return strings.HasPrefix(child, parent+sep)
}

// RelError wraps a failed path operation for callers that want a stable error code.
func ErrorCode(err error) string {
	switch {
	case errors.Is(err, ErrShareNotSet):
		return "share_not_set"
	case errors.Is(err, ErrInvalidPath), errors.Is(err, ErrOutside):
		return "invalid_path"
	case errors.Is(err, ErrInvalidName):
		return "invalid_name"
	case errors.Is(err, ErrNotDir):
		return "not_a_directory"
	case errors.Is(err, ErrNotFile):
		return "not_a_file"
	case os.IsNotExist(err):
		return "not_found"
	default:
		return "internal_error"
	}
}

func ErrorStatus(err error) int {
	switch {
	case errors.Is(err, ErrShareNotSet):
		return 409
	case errors.Is(err, ErrInvalidPath), errors.Is(err, ErrOutside), errors.Is(err, ErrInvalidName),
		errors.Is(err, ErrNotDir), errors.Is(err, ErrNotFile):
		return 400
	case os.IsNotExist(err):
		return 404
	case os.IsPermission(err):
		return 403
	default:
		return 500
	}
}

func ErrorMessage(err error) string {
	switch {
	case errors.Is(err, ErrShareNotSet):
		return "尚未设置共享目录"
	case errors.Is(err, ErrInvalidPath), errors.Is(err, ErrOutside):
		return "路径无效或不在共享目录内"
	case errors.Is(err, ErrInvalidName):
		return "文件名无效"
	case errors.Is(err, ErrNotDir):
		return "目标不是目录"
	case errors.Is(err, ErrNotFile):
		return "目标不是文件"
	case os.IsNotExist(err):
		return "文件或目录不存在"
	default:
		return "操作失败"
	}
}
