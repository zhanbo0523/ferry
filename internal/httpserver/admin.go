package httpserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"

	"github.com/zhanbo0523/ferry/internal/device"
	"github.com/zhanbo0523/ferry/internal/share"
)

type accessResponse struct {
	Port int      `json:"port"`
	URLs []string `json:"urls"`
}

func (s *Server) handleAdminAccess(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
		return
	}
	if !s.requireLocal(w, r) {
		return
	}
	port := listenPort(s.cfg.Addr)
	writeJSON(w, http.StatusOK, accessResponse{Port: port, URLs: lanURLs(port)})
}

func (s *Server) handleAdminShare(w http.ResponseWriter, r *http.Request) {
	if !s.requireLocal(w, r) {
		return
	}
	switch r.Method {
	case http.MethodGet:
		p, err := s.cfg.Share.Root()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "无法读取共享目录")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"path": p})
	case http.MethodPut:
		var body struct {
			Path string `json:"path"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_body", "请求体无效")
			return
		}
		if err := s.cfg.Share.SetRoot(strings.TrimSpace(body.Path)); err != nil {
			writeShareError(w, err)
			return
		}
		p, _ := s.cfg.Share.Root()
		writeJSON(w, http.StatusOK, map[string]string{"path": p})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
	}
}

func (s *Server) handleAdminDirs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
		return
	}
	if !s.requireLocal(w, r) {
		return
	}
	current, parent, entries, err := share.ListLocalDirs(r.URL.Query().Get("path"))
	if err != nil {
		writeShareError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"path":    current,
		"parent":  parent,
		"entries": entries,
	})
}

func (s *Server) handleAdminDevices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
		return
	}
	if !s.requireLocal(w, r) {
		return
	}
	list, err := s.cfg.Devices.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "无法读取设备列表")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"devices": list})
}

func (s *Server) handleAdminTransfers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
		return
	}
	if !s.requireLocal(w, r) {
		return
	}
	list, err := s.cfg.Transfer.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "无法读取传输记录")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"transfers": list})
}

func (s *Server) handleAdminDeviceAction(w http.ResponseWriter, r *http.Request) {
	if !s.requireLocal(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/admin/devices/")
	rest = strings.Trim(rest, "/")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "not_found", "接口不存在")
		return
	}
	id, action := parts[0], parts[1]
	var err error
	switch action {
	case "ban":
		err = s.cfg.Devices.Ban(id)
	case "unban":
		err = s.cfg.Devices.Unban(id)
	default:
		writeError(w, http.StatusNotFound, "not_found", "接口不存在")
		return
	}
	if errors.Is(err, device.ErrNotFound) {
		writeError(w, http.StatusNotFound, "device_not_found", "设备不存在")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "操作失败")
		return
	}
	d, err := s.cfg.Devices.Get(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "操作失败")
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func lanURLs(port int) []string {
	var urls []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return urls
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipnet.IP
			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			if v4 := ip.To4(); v4 != nil {
				urls = append(urls, fmt.Sprintf("http://%s:%d", v4.String(), port))
			}
		}
	}
	return urls
}
