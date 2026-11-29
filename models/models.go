// Package models names the vendor model each voice bot pipeline talks to.
//
// Vendors retire models on their own schedule: the Realtime pipeline used to
// connect without naming one, so it ran on the library's default,
// gpt-4o-realtime-preview, and stopped working when OpenAI shut that down on
// 2026-05-07. Every model is named here instead, overridable per deployment
// with an environment variable.
package models

import "os"

const (
	// DefaultRealtime runs the REALTIME_API pipeline. gpt-realtime and
	// gpt-realtime-mini are retired on 2027-01-20, hence the 2.1 generation.
	DefaultRealtime = "gpt-realtime-2.1-mini"
	// DefaultLLM answers the DEEPGRAM_AND_OPENAI pipeline. OpenAI deprecated
	// gpt-4.1-mini and gpt-4o-mini on 2026-10-14 (shut down 2027-01-14) and
	// names gpt-6-luna as their replacement.
	DefaultLLM = "gpt-6-luna"
	// DefaultLLMReasoningEffort keeps gpt-6-luna from thinking before every
	// spoken reply: its own default is "medium", which a caller hears as a
	// pause. ReasoningEffortModelDefault sends no effort at all, for a
	// VOICE_BOT_LLM_MODEL override that is not a reasoning model.
	DefaultLLMReasoningEffort   = "none"
	ReasoningEffortModelDefault = "default"
	// DefaultSTT is Deepgram's current streaming model; nova-2 is legacy.
	DefaultSTT = "nova-3"
	// DefaultTTS is an Aura-1 voice.
	DefaultTTS = "aura-asteria-en"
)

// Realtime is the OpenAI Realtime model for the REALTIME_API pipeline.
func Realtime() string { return fromEnv("VOICE_BOT_REALTIME_MODEL", DefaultRealtime) }

// LLM is the OpenAI model the DEEPGRAM_AND_OPENAI pipeline answers with.
func LLM() string { return fromEnv("VOICE_BOT_LLM_MODEL", DefaultLLM) }

// LLMReasoningEffort is the reasoning effort sent with each LLM request, or ""
// to send none and leave it to the model.
func LLMReasoningEffort() string {
	effort := fromEnv("VOICE_BOT_LLM_REASONING_EFFORT", DefaultLLMReasoningEffort)
	if effort == ReasoningEffortModelDefault {
		return ""
	}
	return effort
}

// STT is the Deepgram streaming speech-to-text model.
func STT() string { return fromEnv("VOICE_BOT_STT_MODEL", DefaultSTT) }

// TTS is the Deepgram Aura voice the bot speaks with.
func TTS() string { return fromEnv("VOICE_BOT_TTS_MODEL", DefaultTTS) }

func fromEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
