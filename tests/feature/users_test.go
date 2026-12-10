package feature_test

import (
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestCreatingAUserOpensTheBackoffice(t *testing.T) {
	client := tests.New(t)

	client.Command("user:create",
		laraveltest.Answer("¿Cómo se llama?", "Asbel"),
		laraveltest.Answer("¿Con qué correo entra?", "Asbel@Tienda.Bo"),
		laraveltest.Answer("Contraseña", "una-clave-larga"),
		laraveltest.Answer("Otra vez, para confirmar", "una-clave-larga"),
	).AssertSuccessful()

	user := storedUser(t, client, "asbel@tienda.bo")
	if !user.IsAdmin {
		t.Error("el usuario creado no administra la tienda")
	}
	if user.EmailVerifiedAt == nil {
		t.Error("el correo quedó sin verificar, así que la tienda le pediría confirmarlo")
	}
	if !hash.Check("una-clave-larga", user.Password) {
		t.Error("la contraseña no quedó guardada como hash de la que se escribió")
	}
}

func TestAUserWhoDoesNotAdministerTheStore(t *testing.T) {
	client := tests.New(t)

	client.Command("user:create -admin=false",
		laraveltest.Answer("¿Cómo se llama?", "Ana"),
		laraveltest.Answer("¿Con qué correo entra?", "ana@tienda.bo"),
		laraveltest.Answer("Contraseña", "otra-clave-larga"),
		laraveltest.Answer("Otra vez, para confirmar", "otra-clave-larga"),
	).AssertSuccessful()

	if storedUser(t, client, "ana@tienda.bo").IsAdmin {
		t.Error("el usuario administra la tienda aunque se pidió lo contrario")
	}
}
