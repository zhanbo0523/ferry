package httpserver

import (
	"io"
	"net/http"
	"path"
	"strings"
)

func (s *Server) spaHandler() http.Handler {
	var fileSys http.FileSystem
	if s.cfg.Frontend != nil {
		fileSys = http.FS(s.cfg.Frontend)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "not_found", "接口不存在")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "方法不被允许")
			return
		}
		if fileSys == nil {
			http.NotFound(w, r)
			return
		}
		upath := path.Clean("/" + r.URL.Path)
		if serveFile(w, r, fileSys, upath) {
			return
		}
		// SPA fallback
		if serveFile(w, r, fileSys, "/index.html") {
			return
		}
		http.NotFound(w, r)
	})
}

func serveFile(w http.ResponseWriter, r *http.Request, fileSys http.FileSystem, name string) bool {
	f, err := fileSys.Open(strings.TrimPrefix(name, "/"))
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		return false
	}
	rsc, ok := f.(io.ReadSeeker)
	if !ok {
		return false
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), rsc)
	return true
}
