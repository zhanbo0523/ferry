package httpserver

import (
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zhanbo0523/ferry/internal/device"
	"github.com/zhanbo0523/ferry/internal/share"
	"github.com/zhanbo0523/ferry/internal/store"
	"github.com/zhanbo0523/ferry/internal/transfer"
)

const deviceCookie = "device_id"

// Config is the HTTP server wiring.
type Config struct {
	Addr     string
	Store    *store.Store
	Devices  *device.Service
	Share    *share.Service
	Transfer *transfer.Service
	Frontend fs.FS
}

// Server serves the API and the embedded frontend.
type Server struct {
	cfg  Config
	http *http.Server
}

func New(cfg Config) *Server {
	s := &Server{cfg: cfg}
	s.http = &http.Server{
		Addr:              cfg.Addr,
		Handler:           s.routes(),
		ReadHeaderTimeout: 10 * time.Second,
		// Uploads have no size cap in v1; Idle/Write still need to allow large transfers.
		IdleTimeout: 60 * time.Second,
	}
	return s
}

func (s *Server) ListenAndServe() error {
	return s.http.ListenAndServe()
}

func (s *Server) Handler() http.Handler {
	return s.http.Handler
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/session", s.handleSession)
	mux.HandleFunc("/api/devices", s.handleRegister)
	mux.HandleFunc("/api/files", s.handleListFiles)
	mux.HandleFunc("/api/files/download", s.handleDownload)
	mux.HandleFunc("/api/files/upload", s.handleUpload)
	mux.HandleFunc("/api/admin/access", s.handleAdminAccess)
	mux.HandleFunc("/api/admin/share", s.handleAdminShare)
	mux.HandleFunc("/api/admin/dirs", s.handleAdminDirs)
	mux.HandleFunc("/api/admin/devices", s.handleAdminDevices)
	mux.HandleFunc("/api/admin/transfers", s.handleAdminTransfers)
	mux.HandleFunc("/api/admin/devices/", s.handleAdminDeviceAction)
	mux.Handle("/", s.spaHandler())
	return mux
}

type errorBody struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: code, Message: message})
}

func writeShareError(w http.ResponseWriter, err error) {
	writeError(w, share.ErrorStatus(err), share.ErrorCode(err), share.ErrorMessage(err))
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func isLoopbackAddr(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func listenPort(addr string) int {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return 8787
	}
	n, err := strconv.Atoi(port)
	if err != nil {
		return 8787
	}
	return n
}

func (s *Server) requireLocal(w http.ResponseWriter, r *http.Request) bool {
	if !isLoopbackAddr(r.RemoteAddr) {
		writeError(w, http.StatusForbidden, "forbidden", "管理接口仅限本机访问")
		return false
	}
	return true
}

func (s *Server) deviceFromRequest(r *http.Request) (*device.Device, error) {
	c, err := r.Cookie(deviceCookie)
	if err != nil || c.Value == "" {
		return nil, errNotRegistered
	}
	d, err := s.cfg.Devices.Get(c.Value)
	if err != nil {
		return nil, errNotRegistered
	}
	_ = s.cfg.Devices.Touch(d.ID, clientIP(r), r.UserAgent())
	d, err = s.cfg.Devices.Get(d.ID)
	if err != nil {
		return nil, errNotRegistered
	}
	return d, nil
}

func setDeviceCookie(w http.ResponseWriter, id string) {
	http.SetCookie(w, &http.Cookie{
		Name:     deviceCookie,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   365 * 24 * 60 * 60,
	})
}

func joinRel(dir, name string) string {
	dir = strings.Trim(dir, "/")
	if dir == "" {
		return name
	}
	return dir + "/" + name
}
