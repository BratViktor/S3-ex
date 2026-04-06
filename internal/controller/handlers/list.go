package handlers

import (
	"net/http"
)

func (s *Server) ListHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	s.log.DebugContext(ctx, "List request received")

	images, err := s.useCase.GetAllUploaded(ctx)
	if err != nil {
		s.log.ErrorContext(ctx, "Failed to list images", "error", err)
		RespondWithError(w, http.StatusInternalServerError, "Failed to list images")
		return
	}

	var imageDTOs []ImageDTO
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
