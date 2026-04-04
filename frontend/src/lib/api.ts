import { RecommendRequest, RecommendResponse, Camera, HistoryEntry } from "@/types";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export async function getRecommendation(
  request: RecommendRequest
): Promise<RecommendResponse> {
  const response = await fetch(`${API_URL}/api/recommend`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(request),
  });

  if (!response.ok) {
    const error = await response
      .json()
      .catch(() => ({ error: "Unknown error" }));
    throw new Error(
      error.error || `Request failed with status ${response.status}`
    );
  }

  return response.json();
}

export async function getCameras(): Promise<Camera[]> {
  const response = await fetch(`${API_URL}/api/cameras`);
  if (!response.ok) return [];
  return response.json();
}

export async function getHistory(): Promise<HistoryEntry[]> {
  const response = await fetch(`${API_URL}/api/history`);
  if (!response.ok) return [];
  return response.json();
}
