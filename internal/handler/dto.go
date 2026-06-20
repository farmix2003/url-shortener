package handler

type CreateURLRequest struct {
	URL string `json:"url" binding:"required"`
}

type CreateURLResponse struct {
	ShortCode string `json:"short_code"`
}
