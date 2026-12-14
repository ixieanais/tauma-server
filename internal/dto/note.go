package dto

type NoteResponse struct {
	BaseModel
	Name    string  `json:"name"`
	Content *string `json:"content"`
}

type NoteRequest struct {
	Name    string  `json:"name"`
	Content *string `json:"content"`
}
