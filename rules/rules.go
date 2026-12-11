// Package rules wraps Laravel's validation rules with Spanish messages, so
// forms show every problem in the language of the store.
package rules

import (
	"context"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Fail reports, as an error a handler or a helper can return, a problem with one
// field that the rules can't see, such as a name that is already taken.
func Fail(field, message string) error {
	var fields validation.Errors
	fields.Add(field, message)

	return &web.InputError{Fields: fields}
}

var (
	Required  = rule.Message(rule.Required, "Debes completar :attribute.")
	Email     = rule.Message(rule.Email, "Escribe un correo válido.")
	Image     = rule.Message(rule.Image, ":Attribute debe ser una imagen JPG, PNG, GIF o WebP.")
	Password  = rule.Message(rule.Password, ":Attribute debe tener al menos 8 caracteres.")
	Confirmed = rule.Message(rule.Confirmed, "Las dos contraseñas no son iguales.")
)

// Taken reports, in Spanish, a value that another row already has. It wraps the
// rule instead of replacing it, so model.Unique keeps its Ignore for a form
// that edits the row it is checking.
func Taken(unique validation.Rule) validation.Rule {
	return rule.Message(unique, ":Attribute ya está en uso.")
}

func MaxChars(max int) validation.Rule {
	return rule.Message(rule.Max(max), ":Attribute no puede tener más de :max caracteres.")
}

func Between(min, max int64) validation.Rule {
	return rule.Message(rule.Between(min, max), ":Attribute debe estar entre :min y :max.")
}

func AtLeast(min int64) validation.Rule {
	return rule.Message(rule.Min(min), ":Attribute debe ser :min o más.")
}

func OneOf[T rule.Scalar](values ...T) validation.Rule {
	return rule.Message(rule.In(values...), ":Attribute debe ser uno de: :values.")
}

func MaxKB(max int) validation.Rule {
	return rule.Message(rule.Max(max), ":Attribute no puede pesar más de :max KB.")
}

// Phone accepts a Bolivian number: eight digits, which the customer may write
// with spaces, dashes or the +591 prefix. It reads the number the same way the
// store stores it, so what passes here is what gets saved.
var Phone rule.Func = func(_ context.Context, field validation.Field) error {
	if digits := models.NormalizePhone(field.String()); len(digits) != 8 {
		return field.Fail(":Attribute debe tener ocho dígitos, como 70712345.")
	}

	return nil
}

// CI accepts an identity card: its digits, and the optional extension some
// departments add, as in «1234567 LP» or «1234567-1A».
var CI rule.Func = func(_ context.Context, field validation.Field) error {
	value := strings.TrimSpace(field.String())
	digits, extension, _ := strings.Cut(strings.ReplaceAll(value, "-", " "), " ")

	if len(onlyDigits(digits)) != len(digits) || len(digits) < 5 || len(digits) > 10 {
		return field.Fail(":Attribute debe tener entre 5 y 10 dígitos.")
	}
	if extension = strings.TrimSpace(extension); len(extension) > 3 {
		return field.Fail("La extensión de :attribute no puede tener más de 3 caracteres.")
	}

	return nil
}

func onlyDigits(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}

		return -1
	}, value)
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
