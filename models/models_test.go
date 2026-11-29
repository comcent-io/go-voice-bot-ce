package models

import "testing"

func TestDefaultsAreCurrentModels(t *testing.T) {
	for _, key := range []string{"VOICE_BOT_REALTIME_MODEL", "VOICE_BOT_LLM_MODEL", "VOICE_BOT_LLM_REASONING_EFFORT", "VOICE_BOT_STT_MODEL", "VOICE_BOT_TTS_MODEL"} {
		t.Setenv(key, "")
	}

	cases := map[string][2]string{
		"realtime":  {Realtime(), "gpt-realtime-2.1-mini"},
		"llm":       {LLM(), "gpt-6-luna"},
		"reasoning": {LLMReasoningEffort(), "none"},
		"stt":       {STT(), "nova-3"},
		"tts":       {TTS(), "aura-asteria-en"},
	}
	for name, c := range cases {
		if c[0] != c[1] {
			t.Errorf("%s: got %q, want %q", name, c[0], c[1])
		}
	}

	// The model that stopped the Realtime pipeline must never come back as a default.
	if Realtime() == "gpt-4o-realtime-preview" {
		t.Error("Realtime defaults to a shut-down model")
	}
	// OpenAI deprecated these on 2026-10-14; they stop answering on 2027-01-14.
	for _, retired := range []string{"gpt-4.1-mini", "gpt-4.1", "gpt-4o-mini"} {
		if LLM() == retired {
			t.Errorf("LLM defaults to %q, which OpenAI is shutting down", retired)
		}
	}
}

func TestReasoningEffortCanBeLeftToTheModel(t *testing.T) {
	t.Setenv("VOICE_BOT_LLM_REASONING_EFFORT", "low")
	if got := LLMReasoningEffort(); got != "low" {
		t.Errorf("reasoning effort override ignored: %q", got)
	}

	// A non-reasoning override model rejects the parameter, so it can be omitted.
	t.Setenv("VOICE_BOT_LLM_REASONING_EFFORT", "default")
	if got := LLMReasoningEffort(); got != "" {
		t.Errorf("want no reasoning effort sent, got %q", got)
	}
}

func TestEnvironmentOverrides(t *testing.T) {
	t.Setenv("VOICE_BOT_REALTIME_MODEL", "gpt-realtime-2.1")
	t.Setenv("VOICE_BOT_STT_MODEL", "nova-3-general")

	if got := Realtime(); got != "gpt-realtime-2.1" {
		t.Errorf("Realtime override ignored: %q", got)
	}
	if got := STT(); got != "nova-3-general" {
		t.Errorf("STT override ignored: %q", got)
	}
}
