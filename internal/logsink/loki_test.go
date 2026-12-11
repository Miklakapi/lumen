package logsink

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Miklakapi/lumen/internal/config"
)

type push struct {
	Streams []struct {
		Stream map[string]string `json:"stream"`
		Values [][2]string       `json:"values"`
	} `json:"streams"`
}

func TestSendsRecordAboveLevel(t *testing.T) {
	var body push
	var user, password string
	requests := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		user, password, _ = r.BasicAuth()
		data, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(data, &body); err != nil {
			t.Error(err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	cfg := config.LokiConfig{
		URL:       server.URL,
		Timeout:   time.Second,
		BasicAuth: &config.BasicAuthConfig{Username: "lumen", Password: "secret"},
	}
	log := slog.New(NewLoki(cfg, "warn", "panel"))

	log.Info("ignored")
	if requests != 0 {
		t.Fatal("a record below the level was sent")
	}

	log.Error("command failed", "command", "dim", "error", "no backlight")
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}

	if user != "lumen" || password != "secret" {
		t.Errorf("basic auth = %q:%q", user, password)
	}

	stream := body.Streams[0]
	if stream.Stream["job"] != "lumen" || stream.Stream["host"] != "panel" {
		t.Errorf("labels = %v", stream.Stream)
	}

	line := stream.Values[0][1]
	for _, want := range []string{"level=ERROR", `msg="command failed"`, "command=dim", `error="no backlight"`} {
		if !strings.Contains(line, want) {
			t.Errorf("line %q lacks %q", line, want)
		}
	}
	if strings.Contains(line, "time=") {
		t.Errorf("line %q has a time, Loki stores it", line)
	}
}

func TestUnreachableLokiIsNotAnError(t *testing.T) {
	cfg := config.LokiConfig{URL: "http://127.0.0.1:1", Timeout: 100 * time.Millisecond}

	slog.New(NewLoki(cfg, "warn", "panel")).Error("nobody listens")
}
