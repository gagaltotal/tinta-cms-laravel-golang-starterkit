package support

import (
	"strings"

	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

// Meta describes one page of a paginated list. It uses plain numbers so the
// browser builds its own links and never depends on absolute URLs.
type Meta struct {
	CurrentPage int `json:"current_page"`
	LastPage    int `json:"last_page"`
	PerPage     int `json:"per_page"`
	Total       int `json:"total"`
	From        int `json:"from"`
	To          int `json:"to"`
}

// Paged is a page of items with its metadata.
type Paged[T any] struct {
	Data []T  `json:"data"`
	Meta Meta `json:"meta"`
}

// MetaOf reads the numbers of a paginator.
func MetaOf[T any](p *pagination.Paginator[T]) Meta {
	meta := Meta{
		CurrentPage: int(p.CurrentPage()),
		LastPage:    int(p.LastPage()),
		PerPage:     int(p.PerPage()),
		Total:       int(p.Total()),
	}
	if n := len(p.Items()); n > 0 {
		meta.From = (meta.CurrentPage-1)*meta.PerPage + 1
		meta.To = meta.From + n - 1
	}

	return meta
}

// Convert maps every item of a paginator into the shape the page needs.
func Convert[M, T any](p *pagination.Paginator[M], convert func(M) T) Paged[T] {
	items := make([]T, 0, len(p.Items()))
	for _, item := range p.Items() {
		items = append(items, convert(item))
	}

	return Paged[T]{Data: items, Meta: MetaOf(p)}
}

// Query reads one query-string value.
func Query(r *web.Request, name string) string {
	return r.URL.Query().Get(name)
}

// Sorting is a sort order chosen from an allow-list.
type Sorting struct {
	Key       string
	Column    string
	Direction string
}

// Desc reports whether the order is descending.
func (s Sorting) Desc() bool { return s.Direction == "desc" }

// SortFrom reads ?sort= and ?dir= and checks them against allowed, a map from
// the public key to the SQL column. Anything else falls back to the default,
// so a request can never put its own text into an ORDER BY clause.
func SortFrom(r *web.Request, allowed map[string]string, defaultKey, defaultDir string) Sorting {
	key := Query(r, "sort")
	column, ok := allowed[key]
	if !ok {
		key = defaultKey
		column = allowed[defaultKey]
	}
	direction := strings.ToLower(Query(r, "dir"))
	if direction != "asc" && direction != "desc" {
		direction = defaultDir
	}

	return Sorting{Key: key, Column: column, Direction: direction}
}
