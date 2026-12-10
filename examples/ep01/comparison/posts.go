package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"app/comparison/database/sqlc"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type createPostRequest struct {
	Title string `json:"title" validate:"required,max=255"`
	Body  string `json:"body" validate:"required"`
}

type PostHandler struct {
	q         *sqlc.Queries
	validator *validator.Validate
}

func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createPostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Body = strings.TrimSpace(req.Body)
	if err := h.validator.Struct(req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	post, err := h.q.CreatePost(r.Context(), sqlc.CreatePostParams{
		Title: req.Title,
		Body:  req.Body,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create post failed")
		return
	}

	w.Header().Set("Location", "/posts/"+strconv.FormatInt(post.ID, 10))
	writeJSON(w, http.StatusCreated, post)
}

func (h *PostHandler) Show(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "post"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "post not found")
		return
	}

	post, err := h.q.GetPost(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "post not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "get post failed")
		return
	}

	writeJSON(w, http.StatusOK, post)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"message": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
