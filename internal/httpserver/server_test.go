package httpserver

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhanbo0523/ferry/internal/device"
	"github.com/zhanbo0523/ferry/internal/share"
	"github.com/zhanbo0523/ferry/internal/store"
	"github.com/zhanbo0523/ferry/internal/transfer"
)

func newTestServer(t *testing.T) (*Server, *store.Store, string) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.OpenPath(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	root := filepath.Join(dir, "share")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := share.New(st)
	if err := svc.SetRoot(root); err != nil {
		t.Fatal(err)
	}
	s := New(Config{
		Addr:     "0.0.0.0:8787",
		Store:    st,
		Devices:  device.New(st),
		Share:    svc,
		Transfer: transfer.New(st),
	})
	return s, st, dir
}

func doReq(s *Server, method, path, remote string, body io.Reader, contentType string, cookie string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, body)
	r.RemoteAddr = remote
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: deviceCookie, Value: cookie})
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestAdminForbiddenForNonLocal(t *testing.T) {
	s, _, _ := newTestServer(t)
	paths := []struct{ method, path string }{
		{http.MethodGet, "/api/admin/access"},
		{http.MethodGet, "/api/admin/share"},
		{http.MethodPut, "/api/admin/share"},
		{http.MethodGet, "/api/admin/dirs"},
		{http.MethodGet, "/api/admin/devices"},
		{http.MethodPost, "/api/admin/devices/abc/ban"},
		{http.MethodPost, "/api/admin/devices/abc/unban"},
		{http.MethodGet, "/api/admin/transfers"},
	}
	for _, p := range paths {
		w := doReq(s, p.method, p.path, "192.168.1.50:50000", strings.NewReader(`{"path":"/tmp"}`), "application/json", "")
		if w.Code != http.StatusForbidden {
			t.Errorf("%s %s: got %d, want 403; body=%s", p.method, p.path, w.Code, w.Body.String())
		}
		var body errorBody
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body.Error != "forbidden" {
			t.Errorf("%s %s: error=%q, want forbidden", p.method, p.path, body.Error)
		}
	}
}

func TestAdminAllowedForLoopback(t *testing.T) {
	s, _, _ := newTestServer(t)
	for _, remote := range []string{"127.0.0.1:12345", "[::1]:12345"} {
		w := doReq(s, http.MethodGet, "/api/admin/share", remote, nil, "", "")
		if w.Code != http.StatusOK {
			t.Errorf("remote %s: got %d %s", remote, w.Code, w.Body.String())
		}
	}
}

func TestPathTraversalHTTPRejected(t *testing.T) {
	s, _, _ := newTestServer(t)
	id := registerLocal(t, s, "tester")
	for _, p := range []string{"..", "../secret.txt", "docs/../../etc/passwd"} {
		w := doReq(s, http.MethodGet, "/api/files?path="+p, "127.0.0.1:1", nil, "", id)
		if w.Code == http.StatusOK {
			t.Errorf("list path %q should be rejected, got %d %s", p, w.Code, w.Body.String())
		}
		w = doReq(s, http.MethodGet, "/api/files/download?path="+p, "127.0.0.1:1", nil, "", id)
		if w.Code == http.StatusOK {
			t.Errorf("download path %q should be rejected, got %d %s", p, w.Code, w.Body.String())
		}
	}
}

func TestBannedDeviceGets403(t *testing.T) {
	s, _, _ := newTestServer(t)
	id := registerLocal(t, s, "guest")
	w := doReq(s, http.MethodPost, "/api/admin/devices/"+id+"/ban", "127.0.0.1:1", nil, "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("ban: %d %s", w.Code, w.Body.String())
	}
	w = doReq(s, http.MethodGet, "/api/files?path=", "192.168.1.20:1", nil, "", id)
	if w.Code != http.StatusForbidden {
		t.Fatalf("banned list: %d %s", w.Code, w.Body.String())
	}
	var body errorBody
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.Error != "device_banned" {
		t.Fatalf("error=%q", body.Error)
	}
}

func TestUploadDownloadAndCookie(t *testing.T) {
	s, _, _ := newTestServer(t)
	id := registerLocal(t, s, "host")
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", "up.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte("uploaded"))
	_ = mw.Close()
	w := doReq(s, http.MethodPost, "/api/files/upload?path=", "127.0.0.1:1", &buf, mw.FormDataContentType(), id)
	if w.Code != http.StatusOK {
		t.Fatalf("upload: %d %s", w.Code, w.Body.String())
	}
	w = doReq(s, http.MethodGet, "/api/files/download?path=up.txt", "127.0.0.1:1", nil, "", id)
	if w.Code != http.StatusOK {
		t.Fatalf("download: %d %s", w.Code, w.Body.String())
	}
	if w.Body.String() != "uploaded" {
		t.Fatalf("body=%q", w.Body.String())
	}
	w = doReq(s, http.MethodGet, "/api/admin/transfers", "127.0.0.1:1", nil, "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("transfers: %d %s", w.Code, w.Body.String())
	}
	var payload struct {
		Transfers []struct {
			Action string `json:"action"`
			Path   string `json:"path"`
			Status string `json:"status"`
			Size   *int64 `json:"size"`
		} `json:"transfers"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Transfers) != 2 {
		t.Fatalf("transfers=%d body=%s", len(payload.Transfers), w.Body.String())
	}
	for _, rec := range payload.Transfers {
		if rec.Size == nil || *rec.Size != int64(len("uploaded")) {
			t.Fatalf("expected size %d on %s %s, got %#v", len("uploaded"), rec.Action, rec.Path, rec.Size)
		}
	}
}

func TestShareNotSetBlocksFiles(t *testing.T) {
	dir := t.TempDir()
	st, err := store.OpenPath(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	s := New(Config{
		Addr:     "0.0.0.0:8787",
		Store:    st,
		Devices:  device.New(st),
		Share:    share.New(st),
		Transfer: transfer.New(st),
	})
	id := registerLocal(t, s, "guest")
	w := doReq(s, http.MethodGet, "/api/files?path=", "192.168.1.20:1", nil, "", id)
	if w.Code != http.StatusConflict {
		t.Fatalf("got %d %s, want 409", w.Code, w.Body.String())
	}
	var body errorBody
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.Error != "share_not_set" {
		t.Fatalf("error=%q", body.Error)
	}
}

func registerLocal(t *testing.T, s *Server, name string) string {
	t.Helper()
	w := doReq(s, http.MethodPost, "/api/devices", "127.0.0.1:1", strings.NewReader(`{"name":"`+name+`"}`), "application/json", "")
	if w.Code != http.StatusOK {
		t.Fatalf("register: %d %s", w.Code, w.Body.String())
	}
	var d device.Device
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	found := ""
	for _, c := range w.Result().Cookies() {
		if c.Name == deviceCookie {
			found = c.Value
			if !c.HttpOnly {
				t.Fatal("device_id cookie must be HttpOnly")
			}
		}
	}
	if found == "" || found != d.ID {
		t.Fatalf("cookie=%q id=%q", found, d.ID)
	}
	return found
}
