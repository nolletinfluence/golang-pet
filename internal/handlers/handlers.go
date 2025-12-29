package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"restapi-tasks/internal/database"
	"restapi-tasks/internal/models"
	"restapi-tasks/internal/validator"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
)

type Handlers struct {
	store  *database.TaskStore
	logger *zap.Logger
}

func NewHandlers(store *database.TaskStore, logger *zap.Logger) *Handlers {
	validator.Init()
	return &Handlers{
		store:  store,
		logger: logger,
	}
}

func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}

func extractTaskID(r *http.Request) (int, error) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	idStr := pathParts[0]
	return strconv.Atoi(idStr)
}

func (h *Handlers) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	tasks, err := h.store.GetAll(ctx)
	if err != nil {
		h.logger.Error("Failed to get tasks", zap.Error(err))
		respondWithError(w, http.StatusInternalServerError, "Failed to get tasks")
		return
	}
	respondWithJSON(w, http.StatusOK, tasks)
}

func (h *Handlers) GetTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id, err := extractTaskID(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	task, err := h.store.GetById(ctx, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, "Task not found")
		} else {
			h.logger.Error("Failed to get task", zap.Error(err), zap.Int("id", id))
			respondWithError(w, http.StatusInternalServerError, "Failed to get task")
		}
		return
	}
	respondWithJSON(w, http.StatusOK, task)
}

func (h *Handlers) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	defer r.Body.Close()

	var input models.CreateTaskInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	if err := validator.Validate(input); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	task, err := h.store.Create(ctx, input)
	if err != nil {
		h.logger.Error("Failed to create task", zap.Error(err))
		respondWithError(w, http.StatusInternalServerError, "Failed to create task")
		return
	}
	respondWithJSON(w, http.StatusCreated, task)
}

func (h *Handlers) UpdateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id, err := extractTaskID(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	var input models.UpdateTaskInput

	defer r.Body.Close()
	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	if err := validator.Validate(input); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	task, err := h.store.Update(ctx, id, input)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, "Task not found")
		} else {
			h.logger.Error("Failed to update task", zap.Error(err), zap.Int("id", id))
			respondWithError(w, http.StatusInternalServerError, "Failed to update task")
		}
		return
	}

	respondWithJSON(w, http.StatusOK, task)
}

func (h *Handlers) DeleteTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id, err := extractTaskID(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	err = h.store.Delete(ctx, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, "Task not found")
		} else {
			h.logger.Error("Failed to delete task", zap.Error(err), zap.Int("id", id))
			respondWithError(w, http.StatusInternalServerError, "Failed to delete task")
		}
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Task deleted successfully"})
}
