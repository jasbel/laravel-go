package models

import (
	"cmp"
	"context"
	"strconv"
	"strings"

	"go.laravel.com/model"
)

// availableSlug returns base, or the first "base-2", "base-3"... that no row uses yet.
func availableSlug[T any](ctx context.Context, base string) (string, error) {
	base = cmp.Or(base, "item")

	for i := 2; ; i++ {
		taken, err := model.Query[T]().WhereEq("slug", base).Exists(ctx)
		if err != nil {
			return "", err
		}
		if !taken {
			return base, nil
		}

		base = strings.TrimSuffix(base, "-"+strconv.Itoa(i-1)) + "-" + strconv.Itoa(i)
	}
}

var accents = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u",
	"Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U", "Ü", "U",
	"ñ", "n", "Ñ", "n", "¿", "", "¡", "",
)

func slugify(name string) string {
	text := strings.ToLower(strings.TrimSpace(accents.Replace(name)))

	var slug strings.Builder
	dash := false
	for _, r := range text {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			slug.WriteRune(r)
			dash = false
		case r == ' ' || r == '-' || r == '_':
			if !dash && slug.Len() > 0 {
				slug.WriteByte('-')
				dash = true
			}
		}
	}

	return strings.Trim(slug.String(), "-")
}
