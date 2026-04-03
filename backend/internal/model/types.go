package model

type RecommendRequest struct {
	CameraModel        string `json:"camera_model"`
	SceneDescription   string `json:"scene_description"`
	LightingConditions string `json:"lighting_conditions"`
	OutputType         string `json:"output_type"` // "photo" or "video"
	Style              string `json:"style"`        // "cinematic", "documentary", etc.
}

type RecommendResponse struct {
	ISO                string `json:"iso"`
	ShutterSpeed       string `json:"shutter_speed"`
	Aperture           string `json:"aperture"`
	FrameRate          string `json:"frame_rate"`
	Resolution         string `json:"resolution"`
	ColorProfile       string `json:"color_profile"`
	WhiteBalance       string `json:"white_balance"`
	AdditionalSettings string `json:"additional_settings"`
	Tips               string `json:"tips"`
	Summary            string `json:"summary"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type Camera struct {
	ID                    int    `json:"id"`
	Name                  string `json:"name"`
	Brand                 string `json:"brand"`
	Type                  string `json:"type"`
	SensorType            *string `json:"sensor_type"`
	MaxPhotoRes           *string `json:"max_photo_res"`
	MaxVideoRes           *string `json:"max_video_res"`
	MaxFPS                *int    `json:"max_fps"`
	HasAdjustableAperture bool   `json:"has_adjustable_aperture"`
	ApertureRange         *string `json:"aperture_range"`
	ISORange              *string `json:"iso_range"`
	ColorProfiles         *string `json:"color_profiles"`
	HasNDFilter           bool   `json:"has_nd_filter"`
	Stabilization         *string `json:"stabilization"`
}

type HistoryEntry struct {
	ID                 int               `json:"id"`
	CameraModel        string            `json:"camera_model"`
	SceneDescription   string            `json:"scene_description"`
	LightingConditions string            `json:"lighting_conditions"`
	OutputType         string            `json:"output_type"`
	Style              string            `json:"style"`
	Response           RecommendResponse `json:"response"`
	CreatedAt          string            `json:"created_at"`
}
