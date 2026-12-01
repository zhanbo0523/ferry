package httpserver

import (
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"

	"github.com/zhanbo0523/ferry/internal/transfer"
)

type listResponse struct {
	Path    string        `json:"path"`
	Entries []shareEntry  `json:"entries"`
}

type shareEntry struct {
	Name    string `json:"name"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
}

func (s *Server) handleListFiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
		return
	}
	if s.requireDevice(w, r) == nil {
		return
	}
	rel := r.URL.Query().Get("path")
	p, entries, err := s.cfg.Share.List(rel)
	if err != nil {
		writeShareError(w, err)
		return
	}
	out := make([]shareEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, shareEntry{
			Name:    e.Name,
			IsDir:   e.IsDir,
			Size:    e.Size,
			ModTime: e.ModTime.Format("2006-01-02T15:04:05Z"),
		})
	}
	writeJSON(w, http.StatusOK, listResponse{Path: p, Entries: out})
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
		return
	}
	d := s.requireDevice(w, r)
	if d == nil {
		return
	}
	rel := r.URL.Query().Get("path")
	f, info, name, err := s.cfg.Share.OpenFile(rel)
	if err != nil {
		_ = s.record(d.ID, transfer.ActionDownload, rel, transfer.StatusFailed, err.Error(), nil)
		writeShareError(w, err)
		return
	}
	defer f.Close()
	if err := s.record(d.ID, transfer.ActionDownload, rel, transfer.StatusSuccess, "", transfer.SizePtr(info.Size())); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "无法写入传输记录")
		return
	}
	disposition := fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(name))
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeContent(w, r, name, info.ModTime(), f)
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
		return
	}
	d := s.requireDevice(w, r)
	if d == nil {
		return
	}
	rel := r.URL.Query().Get("path")
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		_ = s.record(d.ID, transfer.ActionUpload, rel, transfer.StatusFailed, err.Error(), nil)
		writeError(w, http.StatusBadRequest, "invalid_body", "无法解析上传内容")
		return
	}
	headers := r.MultipartForm.File["file"]
	if len(headers) == 0 {
		headers = r.MultipartForm.File["files"]
	}
	if len(headers) == 0 {
		writeError(w, http.StatusBadRequest, "invalid_body", "没有选择要上传的文件")
		return
	}

	type uploaded struct {
		Name string `json:"name"`
		Path string `json:"path"`
	}
	var saved []uploaded
	var firstErr error
	for _, hdr := range headers {
		src, err := hdr.Open()
		if err != nil {
			firstErr = err
			_ = s.record(d.ID, transfer.ActionUpload, joinRel(rel, filepath.Base(hdr.Filename)), transfer.StatusFailed, err.Error(), transfer.SizePtr(hdr.Size))
			continue
		}
		path, name, err := s.cfg.Share.SaveUpload(rel, hdr.Filename, src)
		src.Close()
		if err != nil {
			firstErr = err
			_ = s.record(d.ID, transfer.ActionUpload, joinRel(rel, filepath.Base(hdr.Filename)), transfer.StatusFailed, err.Error(), transfer.SizePtr(hdr.Size))
			continue
		}
		_ = s.record(d.ID, transfer.ActionUpload, path, transfer.StatusSuccess, "", transfer.SizePtr(hdr.Size))
		saved = append(saved, uploaded{Name: name, Path: path})
	}
	if len(saved) == 0 && firstErr != nil {
		writeShareError(w, firstErr)
		return
	}
	if saved == nil {
		saved = []uploaded{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"files": saved})
}

func (s *Server) record(deviceID, action, path, status, errMsg string, size *int64) error {
	_, err := s.cfg.Transfer.Add(deviceID, action, path, status, errMsg, size)
	return err
}
