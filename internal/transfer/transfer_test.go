package transfer

import (
	"path/filepath"
	"testing"

	"github.com/zhanbo0523/ferry/internal/store"
)

func TestAddAndListSize(t *testing.T) {
	dir := t.TempDir()
	st, err := store.OpenPath(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	svc := New(st)

	if _, err := svc.Add("dev-1", ActionUpload, "a.txt", StatusSuccess, "", SizePtr(12)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Add("dev-1", ActionDownload, "missing.txt", StatusFailed, "not_found", nil); err != nil {
		t.Fatal(err)
	}

	list, err := svc.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("len=%d", len(list))
	}
	byPath := map[string]*int64{}
	for i := range list {
		byPath[list[i].Path] = list[i].Size
	}
	if byPath["missing.txt"] != nil {
		t.Fatalf("expected nil size for unknown record, got %v", *byPath["missing.txt"])
	}
	if byPath["a.txt"] == nil || *byPath["a.txt"] != 12 {
		t.Fatalf("expected size 12, got %#v", byPath["a.txt"])
	}
}
