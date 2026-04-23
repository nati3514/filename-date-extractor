package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const geminiEndpoint = "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:generateContent"

type Result struct {
	StatementDate string `json:"statement_date"` // MM/DD/YYYY
	PaymentPeriod string `json:"payment_period"`  // January 2006
}

type geminiRequest struct {
	Contents         []geminiContent        `json:"contents"`
	GenerationConfig geminiGenerationConfig `json:"generationConfig"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiGenerationConfig struct {
	ResponseMimeType string  `json:"responseMimeType"`
	Temperature      float32 `json:"temperature"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func BuildPrompt(filename string) string {
	return fmt.Sprintf(`You are a data extraction assistant for financial commission files.
Extract the statement date and payment period from this filename.

Filename: %q

Rules:
- statement_date must be in MM/DD/YYYY format. If only month and year are present, use the 1st as the day.
- payment_period must be in "Month YYYY" format (e.g. "April 2025", "June 2024").
- If you cannot determine the date, return empty strings for both fields.
- Return ONLY valid JSON, no explanation, no markdown.

Examples:
- "Amazon_Sales_Jun-2024.xlsx"       → {"statement_date":"06/01/2024","payment_period":"June 2024"}
- "shopify_20250401_report.xlsx"     → {"statement_date":"04/01/2025","payment_period":"April 2025"}
- "ebay April 2025 sales.xlsx"       → {"statement_date":"04/01/2025","payment_period":"April 2025"}
- "etsy-Feburary-2025-earnings.xlsx" → {"statement_date":"02/01/2025","payment_period":"February 2025"}
- "report_final_v2.xlsx"             → {"statement_date":"","payment_period":""}

Return JSON:`, filename)
}

// ExtractDates calls Gemini AI to extract dates from a filename.
// Returns the raw AI response text alongside the parsed result.
func ExtractDates(ctx context.Context, filename string) (rawResponse string, result Result, err error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return "", Result{}, fmt.Errorf("GEMINI_API_KEY environment variable not set")
	}

	prompt := BuildPrompt(filename)
	reqBody := geminiRequest{
		Contents: []geminiContent{
			{Parts: []geminiPart{{Text: prompt}}},
		},
		GenerationConfig: geminiGenerationConfig{
			ResponseMimeType: "application/json",
			Temperature:      0,
		},
	}

	bodyBytes, _ := json.Marshal(reqBody)
	url := fmt.Sprintf("%s?key=%s", geminiEndpoint, apiKey)

	retryDelays := []time.Duration{2 * time.Second, 5 * time.Second, 10 * time.Second}
	var respBytes []byte

	for attempt := 0; attempt <= len(retryDelays); attempt++ {
		if attempt > 0 {
			log.Printf("Retrying (attempt %d)...", attempt)
			time.Sleep(retryDelays[attempt-1])
		}

		httpCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		req, err := http.NewRequestWithContext(httpCtx, http.MethodPost, url, bytes.NewReader(bodyBytes))
		if err != nil {
			cancel()
			return "", Result{}, err
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			cancel()
			if attempt < len(retryDelays) {
				continue
			}
			return "", Result{}, err
		}

		respBytes, _ = io.ReadAll(resp.Body)
		resp.Body.Close()
		cancel()

		if resp.StatusCode == http.StatusOK {
			break
		}
		if (resp.StatusCode == 503 || resp.StatusCode == 429) && attempt < len(retryDelays) {
			continue
		}
		return string(respBytes), Result{}, fmt.Errorf("gemini returned status %d", resp.StatusCode)
	}

	var geminiResp geminiResponse
	if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
		return string(respBytes), Result{}, fmt.Errorf("failed to parse response: %w", err)
	}
	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return string(respBytes), Result{}, fmt.Errorf("empty response from gemini")
	}

	rawText := strings.TrimSpace(geminiResp.Candidates[0].Content.Parts[0].Text)

	var res Result
	if err := json.Unmarshal([]byte(rawText), &res); err != nil {
		return rawText, Result{}, fmt.Errorf("failed to parse AI JSON output: %w", err)
	}

	return rawText, res, nil
}
