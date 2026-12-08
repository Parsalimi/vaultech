package academic

import (
	"context"
	"errors"
	"net/http"

	"vaultech/internal/httpapi"
)

type universityService interface {
	ListUniversities(context.Context, httpapi.Page) ([]University, int, error)
}

type Handler struct {
	service universityService
}

func NewHandler(service universityService) *Handler {
	return &Handler{service: service}
}

// Router returns a local capability router. The production router must mount
// it behind authentication/authorization middleware once that foundation exists.
func (h *Handler) Router() http.Handler {
	router := httpapi.NewRouter()
	router.HandleGET("/api/v1/academic/universities", http.HandlerFunc(h.listUniversities))
	return router
}

type universityListResponse struct {
	Data       []University       `json:"data"`
	Pagination paginationResponse `json:"pagination"`
}

type paginationResponse struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Total  int `json:"total"`
}

func (h *Handler) listUniversities(w http.ResponseWriter, r *http.Request) {
	page, err := httpapi.ParsePage(r)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	universities, total, err := h.service.ListUniversities(r.Context(), page)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpapi.WriteError(w, httpapi.ErrNotFound)
			return
		}
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, universityListResponse{
		Data: universities,
		Pagination: paginationResponse{
			Limit:  page.Limit,
			Offset: page.Offset,
			Total:  total,
		},
	})
}
