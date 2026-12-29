package main

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type failedJSONWriter struct {
	*httptest.ResponseRecorder
}

func (w failedJSONWriter) Write([]byte) (int, error) {
	return 0, errors.New("synthetic writer failure")
}

func TestRespondWithJSON(t *testing.T) {
	w := httptest.NewRecorder()
	respondWithJSON(w, http.StatusCreated, map[string]string{"message": "training"})
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content type = %q", got)
	}
	if got := w.Body.String(); got != `{"message":"training"}` {
		t.Fatalf("body = %q", got)
	}
}

func TestRespondWithJSONWriteFailure(t *testing.T) {
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previous) })

	w := failedJSONWriter{httptest.NewRecorder()}
	respondWithJSON(w, http.StatusAccepted, map[string]string{"message": "training"})
	if w.Code != http.StatusAccepted {
		t.Fatalf("status = %d", w.Code)
	}
	if !strings.Contains(logs.String(), "warning: writing JSON response failed") {
		t.Fatalf("missing write-failure warning")
	}
	if strings.Contains(logs.String(), "synthetic writer failure") {
		t.Fatal("write-failure detail should not be logged")
	}
}
