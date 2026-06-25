package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type schema map[string]any

type responsesService struct {
	client client
	model  string
}

func newResponsesService(baseURL, apiKey, model string) responsesService {
	if strings.TrimSpace(model) == "" {
		model = DefaultChatModel
	}
	return responsesService{
		client: newClient(baseURL, apiKey),
		model:  model,
	}
}

func (s responsesService) generateJSON(ctx context.Context, prompt, schemaName string, outputSchema schema, maxOutputTokens int, target any) error {
	request := responseRequest{
		Model: s.model,
		Input: prompt,
		Store: false,
		Text: responseText{
			Format: responseTextFormat{
				Type:   "json_schema",
				Name:   schemaName,
				Strict: true,
				Schema: outputSchema,
			},
		},
		MaxOutputTokens: maxOutputTokens,
	}

	var response responseResponse
	if err := s.client.postJSON(ctx, "/responses", request, &response); err != nil {
		return fmt.Errorf("create openai response: %w", err)
	}

	output, err := response.outputText()
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(output), target); err != nil {
		return fmt.Errorf("decode structured openai json %q: %w", output, err)
	}
	return nil
}

type responseRequest struct {
	Model           string       `json:"model"`
	Input           string       `json:"input"`
	Store           bool         `json:"store"`
	Text            responseText `json:"text"`
	MaxOutputTokens int          `json:"max_output_tokens,omitempty"`
}

type responseText struct {
	Format responseTextFormat `json:"format"`
}

type responseTextFormat struct {
	Type   string `json:"type"`
	Name   string `json:"name"`
	Strict bool   `json:"strict"`
	Schema schema `json:"schema"`
}

type responseResponse struct {
	Output []struct {
		Type    string `json:"type"`
		Content []struct {
			Type    string `json:"type"`
			Text    string `json:"text"`
			Refusal string `json:"refusal"`
		} `json:"content"`
	} `json:"output"`
	OutputText string `json:"output_text"`
}

func (r responseResponse) outputText() (string, error) {
	if strings.TrimSpace(r.OutputText) != "" {
		return strings.TrimSpace(r.OutputText), nil
	}
	var parts []string
	for _, item := range r.Output {
		for _, content := range item.Content {
			switch content.Type {
			case "output_text":
				if strings.TrimSpace(content.Text) != "" {
					parts = append(parts, content.Text)
				}
			case "refusal":
				return "", fmt.Errorf("openai refused response: %s", strings.TrimSpace(content.Refusal))
			}
		}
	}
	output := strings.TrimSpace(strings.Join(parts, ""))
	if output == "" {
		return "", fmt.Errorf("openai response has no output text")
	}
	return output, nil
}

func stringSchema() schema {
	return schema{"type": "string"}
}

func booleanSchema() schema {
	return schema{"type": "boolean"}
}

func enumSchema(values ...string) schema {
	return schema{"type": "string", "enum": values}
}

func objectSchema(properties map[string]any, required []string) schema {
	return schema{
		"type":                 "object",
		"properties":           properties,
		"required":             required,
		"additionalProperties": false,
	}
}
