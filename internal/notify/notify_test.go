package notify

import "testing"

func TestSubstitute(t *testing.T) {
	got := substitute("curl -s https://x/report/:id/:status", "abc-123", StatusStarted)
	want := "curl -s https://x/report/abc-123/started"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestHealthcheckEmptyCommand(t *testing.T) {
	h := &Healthcheck{Command: "", RunID: "x"}
	if err := h.Start(); err != nil {
		t.Fatal(err)
	}
}
