package handlers

import (
	"encoding/json"
	"github.com/gorilla/mux"
	"net/http"
	"path/filepath"
	"s3-image/internal/logger"
	"time"
)

func (s *Server) UploadHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	s.log.InfoContext(ctx, "upload request received")

	imagesPath := "./images"

	files, err := filepath.Glob(filepath.Join(imagesPath, "*.jpg"))
	if err != nil {
		s.log.ErrorContext(ctx, "glob jpg failed", "error", err)
		RespondWithError(w, http.StatusInternalServerError, "failed to read images")
		return
	}

	jpegFiles, err := filepath.Glob(filepath.Join(imagesPath, "*.jpeg"))
	if err != nil {
		s.log.ErrorContext(ctx, "glob jpeg failed", "error", err)
		return
	}

	pngFiles, err := filepath.Glob(filepath.Join(imagesPath, "*.png"))
	if err != nil {
		s.log.ErrorContext(ctx, "glob png failed", "error", err)
		return
	}

	files = append(files, jpegFiles...)
	files = append(files, pngFiles...)

	if len(files) == 0 {
		RespondWithError(w, http.StatusNotFound, "no images found")
		return
	}

	uploaded := make([]string, 0, len(files))

	for _, filePath := range files {
		img, err := s.useCase.ProcessAndUpload(ctx, filePath)
		if err != nil {
			s.log.WarnContext(ctx, "upload failed",
				"path", filePath,
				"error", err,
			)
			continue
		}
		uploaded = append(uploaded, img.Key)
	}

	RespondWithJSON(w, http.StatusOK, UploadResponse{
		Uploaded: uploaded,
		Count:    len(uploaded),
	})
}
func (s *Server) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	key := vars["key"]

	s.log.InfoContext(ctx, "Delete request received", "key", key)

	// Аналогично download - нужно добавить метод в UseCase

	RespondWithError(w, http.StatusNotImplemented, "not implemented")
}
func (s *Server) ListHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	s.log.DebugContext(ctx, "list request received")

	images, err := s.useCase.GetAllUploaded(ctx)
	if err != nil {
		s.log.ErrorContext(ctx, "list failed", "error", err)
		RespondWithError(w, http.StatusInternalServerError, "failed to list images")
		return
	}

	imageDTOs := make([]ImageDTO, 0, len(images))

	for _, img := range images {
		imageDTOs = append(imageDTOs, ImageDTO{
			Key:          img.Key,
			OriginalName: img.OriginalName,
			Size:         img.Size,
		})
	}

	RespondWithJSON(w, http.StatusOK, ListResponse{
		Images: imageDTOs,
		Count:  len(imageDTOs),
	})
}
func (s *Server) DownloadHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	key := vars["key"]

	s.log.InfoContext(ctx, "Download request received", "key", key)

	// Получаем данные из S3 через репозиторий
	// Нужно добавить метод Download в ImageUseCase или напрямую через репозиторий
	// Для простоты покажем заглушку

	RespondWithError(w, http.StatusNotImplemented, "Download not implemented yet")
}
func LoggingMiddleware(log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Оборачиваем ResponseWriter для захвата статуса
			wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			next.ServeHTTP(wrapped, r)

			log.InfoContext(r.Context(), "HTTP request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", wrapped.statusCode,
				"duration", time.Since(start),
				"remote_addr", r.RemoteAddr,
			)
		})
	}
}

func RecoveryMiddleware(log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					log.ErrorContext(r.Context(), "Panic recovered", "error", err)
					RespondWithError(w, http.StatusInternalServerError, "Internal server error")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
func (s *Server) MoveHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	s.log.InfoContext(ctx, "Move request received")

	images, err := s.useCase.GetAllUploaded(ctx)
	if err != nil {
		s.log.ErrorContext(ctx, "Failed to list images for move", "error", err)
		RespondWithError(w, http.StatusInternalServerError, "Failed to list images")
		return
	}

	var moved []string
	for _, img := range images {
		if err := s.useCase.MoveToProcessed(ctx, img.Key); err != nil {
			s.log.WarnContext(ctx, "Failed to move image", "key", img.Key, "error", err)
			continue
		}
		moved = append(moved, img.Key)
	}

	RespondWithJSON(w, http.StatusOK, MoveResponse{
		Moved: moved,
		Count: len(moved),
	})
}
func RespondWithJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

func RespondWithError(w http.ResponseWriter, status int, message string) {
	RespondWithJSON(w, status, ErrorResponse{
		Error:   http.StatusText(status),
		Code:    status,
		Message: message,
	})
}
