package server

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"game-server/internal/ws"
)

type Server struct {
	addr string         //addr 监听地址（比如 :8080）
	mux  *http.ServeMux // mux 路由分发器（ServeMux）。它会根据 URL 路径决定把请求交给哪个 handler。
}

func New(addr string) *Server {
	s := &Server{
		addr: addr,
		mux:  http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

func (s *Server) Run() error {
	httpServer := &http.Server{
		Addr:        s.addr,
		Handler:     withLogging(s.mux),
		ReadTimeout: 5 * time.Second,
	}

	log.Printf("Listening on %s", s.addr)
	return httpServer.ListenAndServe()
}

// ServeMux 会选 “最长匹配的 pattern”
// 所以 /health 比 / 更长，会优先匹配到 health handler。
// Server 自己持有 mux 可以避免路由没挂到你真正跑的 mux 上
func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/health", s.handleHealth)
	s.mux.HandleFunc("/version", s.handleVersion)
	s.mux.HandleFunc("/ws", ws.HandleWS)

	//“兜底路由”：任何没匹配到的路径都走这里 -> 返回 JSON 404
	s.mux.HandleFunc("/", s.handleNotFound)

}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"version": "0.1.0"})
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]any{
		"error": "not found",
		"path":  r.URL.Path,
	})
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
