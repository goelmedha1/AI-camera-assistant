package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/medhagoel/ai-camera-assistant/backend/internal/model"
	"github.com/medhagoel/ai-camera-assistant/backend/internal/service"
)

type RecommendHandler struct {
	svc *service.CameraService
}

func NewRecommendHandler(svc *service.CameraService) *RecommendHandler {
	return &RecommendHandler{svc: svc}
}

func (h *RecommendHandler) HandleRecommend(w http.ResponseWriter, r *http.Request) {
	var req model.RecommendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.CameraModel == "" {
		writeError(w, http.StatusBadRequest, "camera_model is required")
		return
	}
	if req.SceneDescription == "" {
		writeError(w, http.StatusBadRequest, "scene_description is required")
		return
	}

	recommendation, err := h.svc.GetRecommendation(r.Context(), req)
	if err != nil {
		log.Printf("ERROR: %v", err)
		writeError(w, http.StatusBadGateway, "AI service unavailable")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(recommendation)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(model.ErrorResponse{Error: msg})
}
