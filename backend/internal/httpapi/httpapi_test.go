package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSONRejectsUnknownFieldsAndTrailingValues(t *testing.T) {
	tests := []string{
		`{"name":"test","unexpected":true}`,
		`{"name":"test"}{"name":"second"}`,
	}
	for _, body := range tests {
		t.Run(body, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			rec := httptest.NewRecorder()
			var destination struct {
				Name string `json:"name"`
			}
			if err := DecodeJSON(rec, req, &destination); !errors.Is(err, ErrBadRequest) {
				t.Fatalf("got %v, want bad request", err)
			}
		})
	}
}

func TestDecodeJSONRejectsOversizedBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Repeat("x", int(MaxRequestBodyBytes)+1)))
	rec := httptest.NewRecorder()
	var destination map[string]any
	if err := DecodeJSON(rec, req, &destination); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("got %v, want bad request", err)
	}
}

func TestRouterUsesStableNotFoundAndMethodNotAllowedErrors(t *testing.T) {
	router := NewRouter()
	router.HandleGET("/known", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}))

	for _, test := range []struct {
		name   string
		method string
		path   string
		status int
		code   string
	}{
		{name: "not found", method: http.MethodGet, path: "/missing", status: http.StatusNotFound, code: "not_found"},
		{name: "method not allowed", method: http.MethodPost, path: "/known", status: http.StatusMethodNotAllowed, code: "method_not_allowed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(test.method, test.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != test.status {
				t.Fatalf("got status %d, want %d", rec.Code, test.status)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("got content type %q, want application/json", got)
			}
			if !strings.Contains(rec.Body.String(), `"code":"`+test.code+`"`) {
				t.Fatalf("body %q does not contain error code %q", rec.Body.String(), test.code)
			}
		})
	}
}

func TestWriteErrorDoesNotExposeInternalDetails(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, errors.New("password=secret database detail"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "password=secret") {
		t.Fatalf("internal error leaked: %q", rec.Body.String())
	}
}
