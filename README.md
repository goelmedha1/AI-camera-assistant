# AI Camera Assistant

An AI-powered camera settings advisor. Input your camera model, scene conditions, and desired outcome — get optimal settings for the perfect shot.

## Tech Stack

- **Frontend**: Next.js (TypeScript, Tailwind CSS)
- **Backend**: Go (chi router)
- **AI**: Claude via Anthropic API

## Project Structure

```
├── backend/     # Go API server
├── frontend/    # Next.js web app
└── database/    # SQL migrations (V2)
```

## Quick Start

### Backend

```bash
cd backend
export ANTHROPIC_API_KEY="your-key"
go run ./cmd/server/
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Open http://localhost:3000

## API

### POST /api/recommend

Request:
```json
{
  "camera_model": "DJI Osmo Action 5 Pro",
  "scene_description": "Dog playing at the beach",
  "lighting_conditions": "sunny",
  "output_type": "video",
  "style": "cinematic"
}
```

Response: Structured camera settings (ISO, shutter speed, aperture, frame rate, resolution, color profile, white balance, tips).
