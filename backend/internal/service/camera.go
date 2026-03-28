package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/medhagoel/ai-camera-assistant/backend/internal/model"
)

const systemPrompt = `You are an expert camera settings advisor with deep knowledge of all camera models,
photography, and videography. Given a camera model, scene description, lighting conditions,
output type, and desired style, you recommend optimal camera settings.

You MUST respond with ONLY a valid JSON object (no markdown, no code fences, no explanation outside the JSON)
with this exact structure:
{
  "iso": "recommended ISO value",
  "shutter_speed": "recommended shutter speed",
  "aperture": "recommended aperture or 'Fixed' if not adjustable",
  "frame_rate": "recommended frame rate for video, 'N/A' for photo",
  "resolution": "recommended resolution",
  "color_profile": "recommended color profile for this camera",
  "white_balance": "recommended white balance",
  "additional_settings": "any other relevant settings for this camera",
  "tips": "2-3 practical tips specific to this scenario",
  "summary": "brief 1-2 sentence explanation of why these settings work"
}

Important rules:
- If a setting is not adjustable on the given camera, indicate "Fixed" and note the fixed value.
- Tailor settings to the specific camera model's capabilities and menu options.
- For video, follow the 180-degree shutter rule unless there's a reason not to.
- Consider the scene conditions when recommending settings.`

type CameraService struct {
	client anthropic.Client
}

func NewCameraService(client anthropic.Client) *CameraService {
	return &CameraService{client: client}
}

func (s *CameraService) GetRecommendation(ctx context.Context, req model.RecommendRequest) (*model.RecommendResponse, error) {
	userMsg := fmt.Sprintf(`Camera Model: %s
Scene Description: %s
Lighting Conditions: %s
Output Type: %s
Desired Style: %s`, req.CameraModel, req.SceneDescription, req.LightingConditions, req.OutputType, req.Style)

	message, err := s.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     "claude-sonnet-4-5",
		MaxTokens: 1024,
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(userMsg)),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("claude API error: %w", err)
	}

	var responseText string
	for _, block := range message.Content {
		if block.Type == "text" {
			responseText = block.Text
			break
		}
	}

	if responseText == "" {
		return nil, fmt.Errorf("empty response from claude")
	}

	// Strip markdown code fences if Claude wraps the JSON in ```json ... ```
	responseText = strings.TrimSpace(responseText)
	if strings.HasPrefix(responseText, "```") {
		// Remove opening fence (e.g. ```json or ```)
		if idx := strings.Index(responseText, "\n"); idx != -1 {
			responseText = responseText[idx+1:]
		}
		// Remove closing fence
		if idx := strings.LastIndex(responseText, "```"); idx != -1 {
			responseText = responseText[:idx]
		}
		responseText = strings.TrimSpace(responseText)
	}

	var recommendation model.RecommendResponse
	if err := json.Unmarshal([]byte(responseText), &recommendation); err != nil {
		// Fallback: return raw text in summary if JSON parsing fails
		return &model.RecommendResponse{
			Summary: responseText,
		}, nil
	}

	return &recommendation, nil
}
