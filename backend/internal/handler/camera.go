package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/medhagoel/ai-camera-assistant/backend/internal/repository"
)

type CameraHandler struct {
	repo *repository.CameraRepo
}

func NewCameraHandler(repo *repository.CameraRepo) *CameraHandler {
	return &CameraHandler{repo: repo}
}

func (h *CameraHandler) HandleGetCameras(w http.ResponseWriter, r *http.Request) {
	cameras, err := h.repo.GetAll(r.Context())
	if err != nil {
		log.Printf("ERROR: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to fetch cameras")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cameras)
}
