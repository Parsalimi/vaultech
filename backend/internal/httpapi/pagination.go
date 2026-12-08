package httpapi

import (
	"net/http"
	"strconv"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type Page struct {
	Limit  int
	Offset int
}

func ParsePage(r *http.Request) (Page, error) {
	page := Page{Limit: DefaultPageSize}
	for key, destination := range map[string]*int{"limit": &page.Limit, "offset": &page.Offset} {
		value := r.URL.Query().Get(key)
		if value == "" {
			continue
		}
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			return Page{}, ErrBadRequest
		}
		*destination = parsed
	}
	if page.Limit == 0 || page.Limit > MaxPageSize {
		return Page{}, ErrBadRequest
	}
	return page, nil
}
