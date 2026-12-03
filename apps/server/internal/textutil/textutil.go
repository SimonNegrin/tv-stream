package textutil

import "strings"

var sortArticles = []string{
	"el ", "la ", "los ", "las ", "un ", "una ", "unos ", "unas ",
	"the ", "a ", "an ",
}

// SortTitle normaliza un título para ordenar alfabéticamente
// ignorando artículos iniciales y mayúsculas.
func SortTitle(title string) string {
	t := strings.TrimSpace(strings.ToLower(title))
	for _, article := range sortArticles {
		if strings.HasPrefix(t, article) {
			t = strings.TrimSpace(strings.TrimPrefix(t, article))
			break
		}
	}
	return t
}
