package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"minimal-service/internal/model"
	"minimal-service/internal/repository"
	"minimal-service/pkg/response"
)

// extractID parses a positive integer from the URL tail.
// E.g. "/user/42" with prefix "/user" → 42, true.
func extractID(path, prefix string) (int, bool) {
	trimmed := strings.TrimPrefix(path, prefix)
	trimmed = strings.Trim(trimmed, "/")
	if trimmed == "" {
		return 0, false
	}
	id, err := strconv.Atoi(trimmed)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// UserHandler dispatches CRUD requests for /user routes.
type UserHandler struct {
	repo *repository.UserRepository
}

// NewUserHandler creates a new user handler.
func NewUserHandler(repo *repository.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

// Handle routes the request based on method and path presence of an ID segment.
func (h *UserHandler) Handle(w http.ResponseWriter, r *http.Request) {
	id, hasID := extractID(r.URL.Path, "/user")

	if !hasID {
		switch r.Method {
		case http.MethodPost:
			h.create(w, r)
		default:
			response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.get(w, r, id)
	case http.MethodPut:
		h.update(w, r, id)
	case http.MethodDelete:
		h.delete(w, r, id)
	default:
		response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *UserHandler) create(w http.ResponseWriter, r *http.Request) {
	var u model.User
	if err := decodeJSON(r.Body, &u); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.repo.Create(&u); err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create user")
		return
	}
	response.JSON(w, http.StatusCreated, u)
}

func (h *UserHandler) get(w http.ResponseWriter, r *http.Request, id int) {
	u, err := h.repo.GetByID(id)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to get user")
		return
	}
	response.JSON(w, http.StatusOK, u)
}

func (h *UserHandler) update(w http.ResponseWriter, r *http.Request, id int) {
	var u model.User
	if err := decodeJSON(r.Body, &u); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.repo.Update(id, &u); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "user not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to update user")
		return
	}
	response.JSON(w, http.StatusOK, u)
}

func (h *UserHandler) delete(w http.ResponseWriter, r *http.Request, id int) {
	if err := h.repo.Delete(id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "user not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to delete user")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "user deleted"})
}
