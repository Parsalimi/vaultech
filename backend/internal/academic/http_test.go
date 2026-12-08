package academic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"vaultech/internal/httpapi"
)

type fakeUniversityRepository struct {
	universities []University
	page         httpapi.Page
}

func (f *fakeUniversityRepository) ListUniversities(_ context.Context, page httpapi.Page) ([]University, int, error) {
	f.page = page
	return f.universities, len(f.universities), nil
}

func TestUniversityServiceAndHandlerListReferenceData(t *testing.T) {
	repository := &fakeUniversityRepository{universities: []University{{ID: 1, Name: "University", Country: "IR", City: "Tehran", Active: true}}}
	handler := NewHandler(NewService(repository))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/academic/universities?limit=10&offset=5", nil)
	rec := httptest.NewRecorder()
	handler.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	if repository.page != (httpapi.Page{Limit: 10, Offset: 5}) {
		t.Fatalf("got page %+v", repository.page)
	}
	var body struct {
		Data []University `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Data) != 1 || body.Data[0].Name != "University" {
		t.Fatalf("unexpected response: %+v", body.Data)
	}
}

func TestAcademicHandlerRejectsInvalidPagination(t *testing.T) {
	handler := NewHandler(&fakeUniversityRepository{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/academic/universities?limit=101", nil)
	rec := httptest.NewRecorder()
	handler.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want 400", rec.Code)
	}
}
