# AI Camera Assistant

An AI-powered camera settings advisor. Input your camera model, scene conditions, and desired outcome — get optimal settings for the perfect shot.

## Screenshots

### Request — Enter your camera and scene details
![Request Form](docs/request.png?v=2)

### Response — Get AI-recommended settings
![Response](docs/response.png?v=2)

### History — View and revisit recent queries
![Query History](docs/history.png?v=2)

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
  "scene_description": "Dog playing on a beach near water",
  "lighting_conditions": "sunny",
  "output_type": "video",
  "style": "cinematic"
}
```

Response:
```json
{
  "iso": "100-200",
  "shutter_speed": "1/120s (for 60fps) or 1/100s (for 50fps)",
  "aperture": "Fixed at f/2.8",
  "frame_rate": "60fps or 50fps (depending on region) in 4K",
  "resolution": "4K (3840x2160) or 4K 16:9",
  "color_profile": "D-Log M (for maximum dynamic range and color grading flexibility)",
  "white_balance": "5500K-6000K (Sunny/Daylight preset)",
  "additional_settings": "Enable RockSteady 3.0+ or HorizonSteady for smooth tracking shots; use ND filter (ND8 or ND16) to maintain proper shutter speed in bright conditions; enable 10-bit color if available for better grading; consider 24fps or 30fps for more cinematic motion blur if action isn't too fast",
  "tips": "Use an ND8 or ND16 filter to avoid overexposure and maintain the 180-degree shutter rule in bright beach conditions. Shoot at 60fps to allow slow-motion options in post (conform to 24fps timeline for 2.5x slow-mo). Get low angles close to the dog and water for dramatic cinematic perspectives, and use the camera's excellent stabilization while moving with your subject.",
  "summary": "D-Log M at base ISO with proper ND filtration preserves highlight detail in bright beach scenes while giving maximum flexibility for cinematic color grading. The 60fps frame rate captures smooth action that can be slowed down for dramatic effect while maintaining the filmic shutter speed."
}
```
