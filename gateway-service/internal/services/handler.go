package services

import (
	"encoding/json"
	"net/http"
)

type TaskRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type DeleteTaskRequest struct {
	ID string `json:"id"`
}

type DoneTaskRequest struct {
	ID string `json:"id"`
}

type TaskResponse struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Done    bool   `json:"done"`
}

func HandleCreateTask(svc *GatewayService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req TaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			svc.logger.Error().Err(err).Msg("Invalid request body")
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.Title == "" || req.Content == "" {
			svc.logger.Error().Msg("Title and content are required")
			http.Error(w, "Title and content are required", http.StatusBadRequest)
			return
		}

		id, err := svc.CreateTask(r.Context(), req.Title, req.Content)
		if err != nil {
			svc.logger.Error().Err(err).Msg("Failed to create task")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		resp := TaskResponse{
			ID:      id,
			Title:   req.Title,
			Content: req.Content,
			Done:    false,
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			svc.logger.Error().Err(err).Msg("Failed to encode response")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}
}

func HandleListTasks(svc *GatewayService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tasks, err := svc.ListTasks(r.Context())
		if err != nil {
			svc.logger.Error().Err(err).Msg("Failed to list tasks")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		resp := make([]TaskResponse, len(tasks))
		for i, task := range tasks {
			resp[i] = TaskResponse{
				ID:      task.Id,
				Title:   task.Title,
				Content: task.Content,
				Done:    task.Done,
			}
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			svc.logger.Error().Err(err).Msg("Failed to encode response")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}
}

func HandleDeleteTask(svc *GatewayService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req DeleteTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			svc.logger.Error().Err(err).Msg("Invalid request body")
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.ID == "" {
			svc.logger.Error().Msg("ID is required")
			http.Error(w, "ID is required", http.StatusBadRequest)
			return
		}

		if err := svc.DeleteTask(r.Context(), req.ID); err != nil {
			svc.logger.Error().Err(err).Msg("Failed to delete task")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		resp := map[string]bool{"success": true}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			svc.logger.Error().Err(err).Msg("Failed to encode response")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}
}

func HandleDoneTask(svc *GatewayService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req DoneTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			svc.logger.Error().Err(err).Msg("Invalid request body")
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.ID == "" {
			svc.logger.Error().Msg("ID is required")
			http.Error(w, "ID is required", http.StatusBadRequest)
			return
		}

		if err := svc.DoneTask(r.Context(), req.ID); err != nil {
			svc.logger.Error().Err(err).Msg("Failed to mark task as done")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		resp := map[string]bool{"success": true}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			svc.logger.Error().Err(err).Msg("Failed to encode response")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}
}
