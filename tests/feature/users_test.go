package feature_test

import (
	"os"
	"path/filepath"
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

// Es como se crea el primer administrador al desplegar: ahí no hay terminal a la
// que preguntarle, y la contraseña va en un archivo para que no la vea un ps.
func TestCreatingAUserWithoutAnyoneToAsk(t *testing.T) {
	client := tests.New(t)

	file := filepath.Join(t.TempDir(), "clave")
	if err := os.WriteFile(file, []byte("una-clave-larga\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	client.Command("user:create -name=Asbel -email=Asbel@Tienda.Bo -password-file=" + file).AssertSuccessful()

	user := storedUser(t, client, "asbel@tienda.bo")
	if user.Name != "Asbel" || !user.IsAdmin {
		t.Errorf("se creó %+v", user)
	}
	// El salto de línea del archivo no es parte de la contraseña.
	if !hash.Check("una-clave-larga", user.Password) {
		t.Error("la contraseña guardada no es la del archivo")
	}
}

func TestAnEmailAlreadyTakenStopsTheCommand(t *testing.T) {
	client := tests.New(t)

	file := filepath.Join(t.TempDir(), "clave")
	if err := os.WriteFile(file, []byte("una-clave-larga"), 0o600); err != nil {
		t.Fatal(err)
	}
	flags := " -name=Asbel -email=asbel@tienda.bo -password-file=" + file

	client.Command("user:create" + flags).AssertSuccessful()
	client.Command("user:create" + flags).AssertFailed().AssertErrorOutputContains("Ya hay alguien con asbel@tienda.bo")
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

func TestChangingAPasswordFromTheServer(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)

	client.Command("user:password",
		laraveltest.Answer("¿Correo de la cuenta?", cashier.Email),
		laraveltest.Answer("Contraseña", "clave-nueva-larga"),
		laraveltest.Answer("Otra vez, para confirmar", "clave-nueva-larga"),
	).AssertSuccessful()

	user := storedUser(t, client, cashier.Email)
	if !hash.Check("clave-nueva-larga", user.Password) {
		t.Error("la contraseña nueva no quedó guardada")
	}
}

func TestChangingThePasswordOfNobody(t *testing.T) {
	client := tests.New(t)

	file := filepath.Join(t.TempDir(), "clave")
	if err := os.WriteFile(file, []byte("una-clave-larga"), 0o600); err != nil {
		t.Fatal(err)
	}

	client.Command("user:password -email=nadie@tienda.bo -password-file=" + file).
		AssertFailed().
		AssertErrorOutputContains("no hay nadie con nadie@tienda.bo")
}
