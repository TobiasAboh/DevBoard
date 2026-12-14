package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

type GeminiClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func normalizeModelName(model string) string {
	clean := strings.TrimSpace(model)
	clean = strings.TrimPrefix(clean, "models/")
	if clean == "" {
		return "gemini-2.5-flash"
	}
	return clean
}

func isHighDemandError(errMsg string, errCode int) bool {
	lower := strings.ToLower(errMsg)
	return errCode == 503 || errCode == 429 ||
		strings.Contains(lower, "high demand") ||
		strings.Contains(lower, "overloaded") ||
		strings.Contains(lower, "resource_exhausted") ||
		strings.Contains(lower, "rate limit") ||
		strings.Contains(lower, "quota exceeded") ||
		strings.Contains(lower, "temporarily unavailable")
}

func isModelUnavailableError(errMsg string) bool {
	lower := strings.ToLower(errMsg)
	return strings.Contains(lower, "error (404)") ||
		strings.Contains(lower, "is not found") ||
		strings.Contains(lower, "not supported for generatecontent") ||
		strings.Contains(lower, "deprecated") ||
		strings.Contains(lower, "no longer available")
}

func NewGeminiClient(apiKey, model string) *GeminiClient {
	return &GeminiClient{
		apiKey: apiKey,
		model:  normalizeModelName(model),
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiRequest struct {
	Contents         []geminiContent `json:"contents"`
	GenerationConfig struct {
		Temperature float64 `json:"temperature"`
	} `json:"generationConfig"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error,omitempty"`
}

func (gc *GeminiClient) executeSingleCall(ctx context.Context, modelName, prompt string) (string, error) {
	endpoint := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s",
		modelName, gc.apiKey,
	)

	reqPayload := geminiRequest{
		Contents: []geminiContent{
			{Parts: []geminiPart{{Text: prompt}}},
		},
	}
	reqPayload.GenerationConfig.Temperature = 0.2

	reqBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request payload: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(reqBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create http request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := gc.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("failed to execute Gemini request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	var geminiResp geminiResponse
	if err := json.Unmarshal(respBody, &geminiResp); err != nil {
		return "", fmt.Errorf("failed to parse Gemini response: %w", err)
	}

	if geminiResp.Error != nil && geminiResp.Error.Message != "" {
		return "", fmt.Errorf("Gemini API error (%d): %s", geminiResp.Error.Code, geminiResp.Error.Message)
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("empty response received from Gemini")
	}

	return geminiResp.Candidates[0].Content.Parts[0].Text, nil
}

func (gc *GeminiClient) callModel(ctx context.Context, prompt string) (string, error) {
	if strings.TrimSpace(gc.apiKey) == "" {
		return "", errors.New("Gemini API key is not configured. Please set your API key in Settings.")
	}

	primaryModel := normalizeModelName(gc.model)
	res, err := gc.executeSingleCall(ctx, primaryModel, prompt)
	if err == nil {
		return res, nil
	}

	// If primary model is experiencing high demand (503/429) or retired/unavailable (404), try fallback models automatically
	if isHighDemandError(err.Error(), 0) || isModelUnavailableError(err.Error()) {
		fallbacks := []string{"gemini-2.5-flash", "gemini-2.5-flash-lite", "gemini-2.0-flash", "gemini-2.0-flash-lite"}
		for _, fb := range fallbacks {
			if fb == primaryModel {
				continue
			}
			log.Printf("[GeminiClient] Model %s failed (%v). Retrying with fallback %s...", primaryModel, err, fb)
			fbRes, fbErr := gc.executeSingleCall(ctx, fb, prompt)
			if fbErr == nil {
				log.Printf("[GeminiClient] Succeeded with fallback model %s", fb)
				return fbRes, nil
			}
		}
	}

	return "", err
}

func (gc *GeminiClient) GeneratePlan(ctx context.Context, req *PlanRequest) (*PlanResponse, error) {
	prompt := BuildPlanPrompt(req)
	raw, err := gc.callModel(ctx, prompt)
	if err != nil {
		return nil, err
	}

	cleaned := CleanJSONResponse(raw)
	var plan PlanResponse
	if err := json.Unmarshal([]byte(cleaned), &plan); err != nil {
		return nil, fmt.Errorf("failed to parse generated plan JSON: %w", err)
	}
	return &plan, nil
}

func (gc *GeminiClient) EvaluateTaskCompletion(ctx context.Context, req *EvaluationRequest) (*EvaluationResponse, error) {
	prompt := BuildEvalPrompt(req)
	raw, err := gc.callModel(ctx, prompt)
	if err != nil {
		return nil, err
	}

	cleaned := CleanJSONResponse(raw)
	var eval EvaluationResponse
	if err := json.Unmarshal([]byte(cleaned), &eval); err != nil {
		return nil, fmt.Errorf("failed to parse evaluation JSON: %w", err)
	}
	return &eval, nil
}

func (gc *GeminiClient) ExplainFailure(ctx context.Context, req *FailureExplanationRequest) (*FailureExplanationResponse, error) {
	prompt := BuildFailureExplanationPrompt(req)
	raw, err := gc.callModel(ctx, prompt)
	if err != nil {
		return nil, err
	}

	cleaned := CleanJSONResponse(raw)
	var explanation FailureExplanationResponse
	if err := json.Unmarshal([]byte(cleaned), &explanation); err != nil {
		return nil, fmt.Errorf("failed to parse failure explanation JSON: %w", err)
	}
	return &explanation, nil
}

func (gc *GeminiClient) GenerateDailyTasks(ctx context.Context, req *DailyTaskPromptRequest) (*DailyTaskPromptResponse, error) {
	prompt := BuildDailyTaskPrompt(req)
	raw, err := gc.callModel(ctx, prompt)
	if err != nil {
		return nil, err
	}

	cleaned := CleanJSONResponse(raw)
	var resp DailyTaskPromptResponse
	if err := json.Unmarshal([]byte(cleaned), &resp); err != nil {
		return nil, fmt.Errorf("failed to parse daily tasks JSON: %w", err)
	}
	return &resp, nil
}
