package share

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhanbo0523/ferry/internal/store"
)

func newTestShare(t *testing.T) (*Service, string) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.OpenPath(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	root := filepath.Join(dir, "share")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hello.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "note.md"), []byte("note"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(dir, "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := New(st)
	if err := svc.SetRoot(root); err != nil {
		t.Fatalf("set root: %v", err)
	}
	return svc, dir
}

func TestListRoot(t *testing.T) {
	svc, _ := newTestShare(t)
	p, entries, err := svc.List("")
	if err != nil {
		t.Fatal(err)
	}
	if p != "" {
		t.Fatalf("path = %q", p)
	}
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name] = e.IsDir
	}
	if !names["docs"] || names["hello.txt"] {
		t.Fatalf("unexpected entries: %+v", entries)
	}
}

func TestPathTraversalRejected(t *testing.T) {
	svc, _ := newTestShare(t)
	cases := []string{
		"..",
		"../",
		"../secret.txt",
		"docs/../..",
		"docs/../../secret.txt",
		"/etc/passwd",
		filepath.Join("..", "secret.txt"),
		"docs/../../../secret.txt",
		"..\\secret.txt",
		"docs/..",
	}
	for _, c := range cases {
		_, _, err := svc.List(c)
		if err == nil {
			t.Errorf("List(%q) succeeded, want error", c)
		}
		_, _, _, err = svc.OpenFile(c)
		if err == nil {
			t.Errorf("OpenFile(%q) succeeded, want error", c)
		}
	}
}

func TestOpenInsideFile(t *testing.T) {
	svc, _ := newTestShare(t)
	f, info, name, err := svc.OpenFile("docs/note.md")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if name != "note.md" || info.Size() != 4 {
		t.Fatalf("name=%s size=%d", name, info.Size())
	}
}

func TestSymlinkOutsideRejected(t *testing.T) {
	svc, dir := newTestShare(t)
	root := filepath.Join(dir, "share")
	outside := filepath.Join(dir, "secret.txt")
	link := filepath.Join(root, "sneak.txt")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	_, _, _, err := svc.OpenFile("sneak.txt")
	if err == nil {
		t.Fatal("expected symlink pointing outside share to be rejected")
	}
	if !isPathError(err) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUploadRejectsBadNames(t *testing.T) {
	svc, _ := newTestShare(t)
	bads := []string{"", ".", "..", `a\b`}
	for _, name := range bads {
		_, _, err := svc.SaveUpload("", name, strings.NewReader("x"))
		if err == nil {
			t.Errorf("SaveUpload name %q succeeded", name)
		}
	}
	// Path components are stripped; "folder/ok.txt" is stored as "ok.txt".
	rel, name, err := svc.SaveUpload("", "folder/ok.txt", strings.NewReader("x"))
	if err != nil {
		t.Fatalf("stripped upload: %v", err)
	}
	if name != "ok.txt" || rel != "ok.txt" {
		t.Fatalf("rel=%s name=%s", rel, name)
	}
}

func TestUploadAndDownload(t *testing.T) {
	svc, _ := newTestShare(t)
	rel, name, err := svc.SaveUpload("docs", "new.txt", strings.NewReader("payload"))
	if err != nil {
		t.Fatal(err)
	}
	if name != "new.txt" || rel != "docs/new.txt" {
		t.Fatalf("rel=%s name=%s", rel, name)
	}
	f, _, _, err := svc.OpenFile("docs/new.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "payload" {
		t.Fatalf("got %q", b)
	}
}

func TestShareNotSet(t *testing.T) {
	dir := t.TempDir()
	st, err := store.OpenPath(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	svc := New(st)
	_, _, err = svc.List("")
	if err != ErrShareNotSet {
		t.Fatalf("got %v, want ErrShareNotSet", err)
	}
}

func isPathError(err error) bool {
	return err == ErrInvalidPath || err == ErrOutside || ErrorCode(err) == "invalid_path"
}
