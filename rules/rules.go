// Package rules wraps Laravel's validation rules with Spanish messages, so
// forms show every problem in the language of the store.
package rules

import (
	"context"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Fail reports, as an error a handler or a helper can return, a problem with one
// field that the rules can't see, such as a name that is already taken.
func Fail(field, message string) error {
	var fields validation.Errors
	fields.Add(field, message)

	return &web.InputError{Fields: fields}
}

var (
	Required = rule.Message(rule.Required, "Debes completar :attribute.")
	Email    = rule.Message(rule.Email, "Escribe un correo válido.")
	Image    = rule.Message(rule.Image, ":Attribute debe ser una imagen JPG, PNG, GIF o WebP.")
)

func MaxChars(max int) validation.Rule {
	return rule.Message(rule.Max(max), ":Attribute no puede tener más de :max caracteres.")
}

func Between(min, max int64) validation.Rule {
	return rule.Message(rule.Between(min, max), ":Attribute debe estar entre :min y :max.")
}

func AtLeast(min int64) validation.Rule {
	return rule.Message(rule.Min(min), ":Attribute debe ser :min o más.")
}

func OneOf(values ...string) validation.Rule {
	return rule.Message(rule.In(values...), ":Attribute debe ser uno de: :values.")
}

func MaxKB(max int) validation.Rule {
	return rule.Message(rule.Max(max), ":Attribute no puede pesar más de :max KB.")
}

var Slug rule.Func = func(_ context.Context, field validation.Field) error {
	slug := field.String()
	if strings.ContainsFunc(slug, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-')
	}) {
		return field.Fail(":Attribute solo puede tener letras minúsculas, números y guiones.")
	}

	return nil
}
