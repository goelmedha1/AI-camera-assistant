package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/medhagoel/ai-camera-assistant/backend/internal/model"
	"github.com/medhagoel/ai-camera-assistant/backend/internal/repository"
)

type HistoryHandler struct {
	repo *repository.HistoryRepo
}

func NewHistoryHandler(repo *repository.HistoryRepo) *HistoryHandler {
	return &HistoryHandler{repo: repo}
}

func (h *HistoryHandler) HandleGetHistory(w http.ResponseWriter, r *http.Request) {
	entries, err := h.repo.GetRecent(r.Context(), 20)
	if err != nil {
		log.Printf("ERROR: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to fetch history")
		return
	}

	if entries == nil {
		entries = []model.HistoryEntry{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entries)
}
