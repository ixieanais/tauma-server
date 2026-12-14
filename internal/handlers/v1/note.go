package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"uuid"

	"tauma-server/internal/dto"
	"tauma-server/internal/httputil"
	"tauma-server/internal/repositories"
	"tauma-server/internal/services"

	"charm.land/log/v2"
)

type NoteHandler struct {
	service *services.NoteService
}

func NewNoteHandler(service *services.NoteService) *NoteHandler {
	return &NoteHandler{service: service}
}

// Create godoc
//
//	@Summary		Create a note
//	@Description	Create a note by id
//	@Tags			notes
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		dto.NoteRequest	true	"Note Creation Details"
//	@Success		201		{object}	dto.NoteResponse
//	@Failure		400		{object}	httputil.HTTPError
//	@Failure		404		{object}	httputil.HTTPError
//	@Failure		500		{object}	httputil.HTTPError
//	@Router			/notes [post]
func (h *NoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req dto.NoteRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		httputil.WriteError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	input := services.CreateNoteInput{
		Name:    req.Name,
		Content: req.Content,
	}

	note, err := h.service.Create(r.Context(), input)
	if err != nil {
		log.Error("failed to create note", "error", err.Error())

		httputil.WriteError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	response := dto.NoteResponse{
		ID:        note.ID,
		Name:      note.Name,
		Content:   note.Content,
		CreatedAt: note.CreatedAt,
		UpdatedAt: note.UpdatedAt,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// GetAll godoc
//
//	@Summary		Get all notes
//	@Description	Get all notes
//	@Tags			notes
//	@Accept			json
//	@Produce		json
//	@Success		200			{array}		dto.NoteResponse
//	@Failure		400			{object}	httputil.HTTPError
//	@Failure		404			{object}	httputil.HTTPError
//	@Failure		500			{object}	httputil.HTTPError
//	@Router			/notes [get]
func (h *NoteHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	notes, err := h.service.GetAll(r.Context())
	if err != nil {
		log.Error("failed to get notes", "error", err.Error())

		httputil.WriteError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	response := make([]dto.NoteResponse, 0, len(notes))
	for _, note := range notes {
		response = append(response, dto.NoteResponse{
			ID:        note.ID,
			Name:      note.Name,
			Content:   note.Content,
			CreatedAt: note.CreatedAt,
			UpdatedAt: note.UpdatedAt,
		})
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Get godoc
//
//	@Summary		Get a note
//	@Description	Get a note by ID
//	@Tags			notes
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string	true	"Note ID"	format(uuid)
//	@Success		200	{object}	dto.NoteResponse
//	@Failure		400	{object}	httputil.HTTPError
//	@Failure		404	{object}	httputil.HTTPError
//	@Failure		500	{object}	httputil.HTTPError
//	@Router			/notes/{id} [get]
func (h *NoteHandler) Get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rawID := r.PathValue("id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		httputil.WriteError(w, "invalid id type", http.StatusBadRequest)
		return
	}

	note, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrNoteNotFound) {
			httputil.WriteError(w, "note not found", http.StatusNotFound)
			return
		}

		log.Error("failed to get note", "error", err.Error())

		httputil.WriteError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	response := dto.NoteResponse{
		ID:        note.ID,
		Name:      note.Name,
		Content:   note.Content,
		CreatedAt: note.CreatedAt,
		UpdatedAt: note.UpdatedAt,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Update godoc
//
//	@Summary		Update a note
//	@Description	Update a note by ID
//	@Tags			notes
//	@Accept			json
//	@Produce		json
//	@Param			id		path	string			true	"Note ID"	format(uuid)
//	@Param			payload	body	dto.NoteRequest	true	"Note Updation Details"
//	@Success		204		"No Content"
//	@Failure		400		{object}	httputil.HTTPError
//	@Failure		404		{object}	httputil.HTTPError
//	@Failure		500		{object}	httputil.HTTPError
//	@Router			/notes/{id} [put]
func (h *NoteHandler) Update(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		httputil.WriteError(w, "invalid id type", http.StatusBadRequest)
		return
	}

	var req dto.NoteRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		httputil.WriteError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	input := services.UpdateNoteInput{
		ID:      id,
		Name:    req.Name,
		Content: req.Content,
	}

	if err := h.service.Update(r.Context(), input); err != nil {
		if errors.Is(err, services.ErrNoteNotFound) {
			httputil.WriteError(w, "note not found", http.StatusNotFound)
			return
		}

		log.Error("failed to update note", "error", err.Error())

		httputil.WriteError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Delete godoc
//
//	@Summary		Delete a note
//	@Description	Delete a note by ID
//	@Tags			notes
//	@Accept			json
//	@Produce		json
//	@Param			id	path	string	true	"Note ID"	format(uuid)
//	@Success		204	"No Content"
//	@Failure		400	{object}	httputil.HTTPError
//	@Failure		404	{object}	httputil.HTTPError
//	@Failure		500	{object}	httputil.HTTPError
//	@Router			/notes/{id} [delete]
func (h *NoteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		httputil.WriteError(w, "invalid id type", http.StatusBadRequest)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, services.ErrNoteNotFound) {
			httputil.WriteError(w, "note not found", http.StatusNotFound)
			return
		}

		log.Error("failed to delete note", "error", err.Error())

		httputil.WriteError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func RegisterNoteRoutes(
	mux *http.ServeMux,
	nr repositories.NoteRepository,
) {
	s := services.NewNoteService(nr)
	h := NewNoteHandler(s)

	mux.HandleFunc("POST /api/v1/notes", h.Create)
	mux.HandleFunc("GET /api/v1/notes", h.GetAll)
	mux.HandleFunc("GET /api/v1/notes/{id}", h.Get)
	mux.HandleFunc("PUT /api/v1/notes/{id}", h.Update)
	mux.HandleFunc("DELETE /api/v1/notes/{id}", h.Delete)
}
