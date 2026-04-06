package handlers

type UploadResponse struct {
	Uploaded []string `json:"uploaded"`
	Count    int      `json:"count"`
}

type ListResponse struct {
	Images []ImageDTO `json:"images"`
	Count  int        `json:"count"`
}

type ImageDTO struct {
	Key          string `json:"key"`
	OriginalName string `json:"original_name,omitempty"`
	Size         int64  `json:"size,omitempty"`
	UploadedAt   string `json:"uploaded_at,omitempty"`
}

type MoveResponse struct {
	Moved []string `json:"moved"`
	Count int      `json:"count"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}
