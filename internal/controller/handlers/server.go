package handlers

import (
	"net/http"
	"s3-image/internal/usecase"

	"github.com/gorilla/mux"
	"s3-image/internal/logger"
)

type Server struct {
	router  *mux.Router
	useCase usecase.ImageUseCase
	log     logger.Logger
}

func NewServer(useCase usecase.ImageUseCase, log logger.Logger) *Server {
	s := &Server{
		router:  mux.NewRouter(),
		useCase: useCase,
		log:     log,
	}
	s.setupRoutes()
	s.setupMiddleware()
	return s
}

func (s *Server) setupRoutes() {
	s.router.HandleFunc("/", s.ServeUI).Methods("GET")
	s.router.HandleFunc("/api/upload", s.UploadHandler).Methods("POST", "GET")
	s.router.HandleFunc("/api/list", s.ListHandler).Methods("GET")
	s.router.HandleFunc("/api/move", s.MoveHandler).Methods("POST", "GET")
	s.router.HandleFunc("/api/download/{key}", s.DownloadHandler).Methods("GET")
	s.router.HandleFunc("/api/delete/{key}", s.DeleteHandler).Methods("DELETE")
}

func (s *Server) setupMiddleware() {
	s.router.Use(CORSMiddleware)
	s.router.Use(RecoveryMiddleware(s.log))
	s.router.Use(LoggingMiddleware(s.log))
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) ServeUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(uiHTML))
}
