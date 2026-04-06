package handlers

import (
	"net/http"
)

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
