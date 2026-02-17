package models

type CreateTodoRequest struct {
	Title string `json:"title"`
}

type SuccesResponse struct {
	Message string `json:"message"`
}
