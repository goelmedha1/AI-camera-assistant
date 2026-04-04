package repository

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/medhagoel/ai-camera-assistant/backend/internal/model"
)

type CameraRepo struct {
	pool *pgxpool.Pool
}

func NewCameraRepo(pool *pgxpool.Pool) *CameraRepo {
	return &CameraRepo{pool: pool}
}

func (r *CameraRepo) GetAll(ctx context.Context) ([]model.Camera, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, brand, type, sensor_type, max_photo_res, max_video_res,
		       max_fps, has_adjustable_aperture, aperture_range, iso_range,
		       color_profiles, has_nd_filter, stabilization
		FROM cameras ORDER BY brand, name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cameras []model.Camera
	for rows.Next() {
		var c model.Camera
		err := rows.Scan(
			&c.ID, &c.Name, &c.Brand, &c.Type, &c.SensorType,
			&c.MaxPhotoRes, &c.MaxVideoRes, &c.MaxFPS,
			&c.HasAdjustableAperture, &c.ApertureRange, &c.ISORange,
			&c.ColorProfiles, &c.HasNDFilter, &c.Stabilization,
		)
		if err != nil {
			return nil, err
		}
		cameras = append(cameras, c)
	}
	return cameras, rows.Err()
}

func (r *CameraRepo) GetByName(ctx context.Context, name string) (*model.Camera, error) {
	var c model.Camera
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, brand, type, sensor_type, max_photo_res, max_video_res,
		       max_fps, has_adjustable_aperture, aperture_range, iso_range,
		       color_profiles, has_nd_filter, stabilization
		FROM cameras WHERE LOWER(name) = LOWER($1)
	`, strings.TrimSpace(name)).Scan(
		&c.ID, &c.Name, &c.Brand, &c.Type, &c.SensorType,
		&c.MaxPhotoRes, &c.MaxVideoRes, &c.MaxFPS,
		&c.HasAdjustableAperture, &c.ApertureRange, &c.ISORange,
		&c.ColorProfiles, &c.HasNDFilter, &c.Stabilization,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}
