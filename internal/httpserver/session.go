package httpserver

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/zhanbo0523/ferry/internal/device"
)

var errNotRegistered = errors.New("not_registered")

type sessionResponse struct {
	Registered bool           `json:"registered"`
	IsLocal    bool           `json:"isLocal"`
	ShareReady bool           `json:"shareReady"`
	Device     *device.Device `json:"device"`
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
		return
	}
	shareReady := false
	if root, err := s.cfg.Share.Root(); err == nil && root != "" {
		shareReady = true
	}
	resp := sessionResponse{
		IsLocal:    isLoopbackAddr(r.RemoteAddr),
		ShareReady: shareReady,
	}
	d, err := s.deviceFromRequest(r)
	if err != nil {
		writeJSON(w, http.StatusOK, resp)
		return
	}
	resp.Registered = true
	resp.Device = d
	writeJSON(w, http.StatusOK, resp)
}

type registerRequest struct {
	Name string `json:"name"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
		return
	}
	// If a valid cookie already exists, return that device instead of creating another.
	if d, err := s.deviceFromRequest(r); err == nil {
		writeJSON(w, http.StatusOK, d)
		return
	}
	var body registerRequest
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := dec.Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "请求体无效")
		return
	}
	d, err := s.cfg.Devices.Register(strings.TrimSpace(body.Name), clientIP(r), r.UserAgent())
	if errors.Is(err, device.ErrInvalidName) {
		writeError(w, http.StatusBadRequest, "invalid_name", "请填写有效的设备名称")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "登记失败")
		return
	}
	setDeviceCookie(w, d.ID)
	writeJSON(w, http.StatusOK, d)
}

// requireDevice loads the current device, rejects unregistered or banned callers,
// and is used by file browse/upload/download. Ban is re-read on every request.
func (s *Server) requireDevice(w http.ResponseWriter, r *http.Request) *device.Device {
	d, err := s.deviceFromRequest(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "not_registered", "请先登记设备名称")
		return nil
	}
	banned, err := s.cfg.Devices.IsBanned(d.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "无法检查设备状态")
		return nil
	}
	if banned {
		writeError(w, http.StatusForbidden, "device_banned", "当前设备已被禁止访问")
		return nil
	}
	return d
}
