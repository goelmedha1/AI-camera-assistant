export interface RecommendRequest {
  camera_model: string;
  scene_description: string;
  lighting_conditions: string;
  output_type: "photo" | "video";
  style: string;
}

export interface RecommendResponse {
  iso: string;
  shutter_speed: string;
  aperture: string;
  frame_rate: string;
  resolution: string;
  color_profile: string;
  white_balance: string;
  additional_settings: string;
  tips: string;
  summary: string;
}
