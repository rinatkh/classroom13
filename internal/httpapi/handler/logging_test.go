package handler

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/rinatkh/classroom13/internal/logging"
)

func TestResponseFailureLogsWithoutLeakingData(t *testing.T) {
	var output bytes.Buffer
	logger, err := logging.New(&output, "http-test", "DEBUG", "json")
	if err != nil {
		t.Fatal(err)
	}
	previous := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(previous) })
	writer := &responseWriterMock{header: make(http.Header)}
	writeJSON(writer, http.StatusOK, map[string]string{"title": "private-body-value"})
	log := output.String()
	if !strings.Contains(log, `"level":"ERROR"`) || strings.Contains(log, "private-") {
		t.Fatalf("unsafe/missing log: %s", log)
	}
	if writer.status != http.StatusOK {
		t.Fatalf("response already started: status=%d", writer.status)
	}
}
