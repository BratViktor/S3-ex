package handlers

import (
	"net/http"

	"github.com/gorilla/mux"
)

func (s *Server) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	key := vars["key"]

	s.log.InfoContext(ctx, "Delete request received", "key", key)

	// Аналогично download - нужно добавить метод в UseCase

	RespondWithError(w, http.StatusNotImplemented, "Delete not implemented yet")
}
