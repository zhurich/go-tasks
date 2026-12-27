package verify

type sendRequest struct {
	Email string `json:"email"`
}

type sendResponse struct {
	Message string `json:"message"`
}
