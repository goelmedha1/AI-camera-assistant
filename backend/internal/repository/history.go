package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/medhagoel/ai-camera-assistant/backend/internal/model"
)

type HistoryRepo struct {
	pool *pgxpool.Pool
}

func NewHistoryRepo(pool *pgxpool.Pool) *HistoryRepo {
	return &HistoryRepo{pool: pool}
}

func (r *HistoryRepo) Save(ctx context.Context, req model.RecommendRequest, resp model.RecommendResponse) error {
	responseJSON, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO query_history (camera_model, scene_description, lighting_conditions, output_type, style, response_json)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, req.CameraModel, req.SceneDescription, req.LightingConditions, req.OutputType, req.Style, responseJSON)
	return err
}

func (r *HistoryRepo) GetRecent(ctx context.Context, limit int) ([]model.HistoryEntry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, camera_model, scene_description, lighting_conditions, output_type, style, response_json, created_at
		FROM query_history ORDER BY created_at DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []model.HistoryEntry
	for rows.Next() {
		var e model.HistoryEntry
		var responseJSON []byte
		var createdAt time.Time
		err := rows.Scan(
			&e.ID, &e.CameraModel, &e.SceneDescription, &e.LightingConditions,
			&e.OutputType, &e.Style, &responseJSON, &createdAt,
		)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(responseJSON, &e.Response)
		e.CreatedAt = createdAt.Format(time.RFC3339)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
