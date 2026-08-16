package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"coresample/internal/domain"
	"coresample/internal/service"
	"coresample/internal/store"
)

func TestCreateResponsesContainCanonicalServerState(t *testing.T) {
	router := NewRouter(service.NewService(store.NewMemoryStore()))

	boxResponse := performJSONRequest(t, router, http.MethodPost, "/coreboxes", `{"id":"BOX1","start_depth":0,"end_depth":100}`)
	if boxResponse.Code != http.StatusCreated {
		t.Fatalf("expected box status %d, got %d: %s", http.StatusCreated, boxResponse.Code, boxResponse.Body.String())
	}
	var box domain.CoreBox
	if err := json.Unmarshal(boxResponse.Body.Bytes(), &box); err != nil {
		t.Fatal(err)
	}
	if box.ID != "BOX1" || box.CreatedAt.IsZero() {
		t.Fatalf("expected canonical box response, got %+v", box)
	}

	appResponse := performJSONRequest(t, router, http.MethodPost, "/applications", `{"id":"APP1","box_id":"BOX1","start_depth":20,"end_depth":30}`)
	if appResponse.Code != http.StatusCreated {
		t.Fatalf("expected application status %d, got %d: %s", http.StatusCreated, appResponse.Code, appResponse.Body.String())
	}
	var app domain.SampleApplication
	if err := json.Unmarshal(appResponse.Body.Bytes(), &app); err != nil {
		t.Fatal(err)
	}
	if app.Status != domain.StatusPending || app.CreatedAt.IsZero() {
		t.Fatalf("expected pending application with server timestamp, got %+v", app)
	}
}

func performJSONRequest(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
