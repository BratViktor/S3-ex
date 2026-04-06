package handlers

import (
	"net/http"
	"path/filepath"
)

func (s *Server) UploadHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	s.log.InfoContext(ctx, "Upload request received")

	imagesPath := "./images"
	files, err := filepath.Glob(filepath.Join(imagesPath, "*.jpg"))
	if err != nil {
		s.log.ErrorContext(ctx, "Failed to read images directory", "error", err)
		RespondWithError(w, http.StatusInternalServerError, "Failed to read images")
		return
	}
	jpegFiles, _ := filepath.Glob(filepath.Join(imagesPath, "*.jpeg"))
	pngFiles, _ := filepath.Glob(filepath.Join(imagesPath, "*.png"))
	files = append(files, jpegFiles...)
	files = append(files, pngFiles...)

	if len(files) == 0 {
		RespondWithError(w, http.StatusNotFound, "No images found in ./images folder")
		return
	}

	var uploaded []string
	for _, filePath := range files {
		img, err := s.useCase.ProcessAndUpload(ctx, filePath)
		if err != nil {
			s.log.WarnContext(ctx, "Failed to upload image", "path", filePath, "error", err)
			continue
		}
		uploaded = append(uploaded, img.Key)
	}

	RespondWithJSON(w, http.StatusOK, UploadResponse{
		Uploaded: uploaded,
		Count:    len(uploaded),
	})
}
