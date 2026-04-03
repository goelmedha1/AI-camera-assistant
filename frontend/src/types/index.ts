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

export interface Camera {
  id: number;
  name: string;
  brand: string;
  type: string;
}

export interface HistoryEntry {
  id: number;
  camera_model: string;
  scene_description: string;
  lighting_conditions: string;
  output_type: string;
  style: string;
  response: RecommendResponse;
  created_at: string;
}
