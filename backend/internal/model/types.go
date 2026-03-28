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
