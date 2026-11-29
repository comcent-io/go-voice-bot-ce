package chatgpt

import (
	"encoding/json"
	"testing"
)

func requestBody(t *testing.T) map[string]any {
	t.Helper()
	raw, err := json.Marshal(llmRequest(nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestLLMRequestAsksForNoReasoningByDefault(t *testing.T) {
	t.Setenv("VOICE_BOT_LLM_MODEL", "")
	t.Setenv("VOICE_BOT_LLM_REASONING_EFFORT", "")

	body := requestBody(t)
	if body["model"] != "gpt-6-luna" {
		t.Errorf("model = %v, want gpt-6-luna", body["model"])
	}
	reasoning, _ := body["reasoning"].(map[string]any)
	if reasoning["effort"] != "none" {
		t.Errorf("reasoning = %v, want effort none", body["reasoning"])
	}
}

func TestLLMRequestOmitsReasoningForANonReasoningModel(t *testing.T) {
	t.Setenv("VOICE_BOT_LLM_MODEL", "gpt-4.1-mini")
	t.Setenv("VOICE_BOT_LLM_REASONING_EFFORT", "default")

	if reasoning, ok := requestBody(t)["reasoning"].(map[string]any); ok && reasoning["effort"] != nil {
		t.Errorf("sent reasoning effort %v to a model that rejects it", reasoning["effort"])
	}
}
