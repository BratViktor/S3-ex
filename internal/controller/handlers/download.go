package handlers

import (
	"net/http"

	"github.com/gorilla/mux"
)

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
