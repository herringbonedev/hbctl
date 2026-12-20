package local

import "testing"

func TestSkipOllamaForHostedProvider(t *testing.T) {
	t.Setenv("HBCTL_SKIP_OLLAMA", "true")
	if !skipOllama("ollama") {
		t.Fatal("expected Ollama to be skipped")
	}
	if skipOllama("fingerprint-tuner") {
		t.Fatal("tuner must not be skipped")
	}
	t.Setenv("HBCTL_SKIP_OLLAMA", "")
	if skipOllama("ollama") {
		t.Fatal("Ollama must remain the default")
	}
}
