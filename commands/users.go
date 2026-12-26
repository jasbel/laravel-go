package commands

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// La longitud mínima de la contraseña, la misma que piden las cuentas de los
// clientes en rules.Password.
const minPassword = 8

// CreateUser abre el backoffice a una persona. El seeder «admin» deja un usuario
// con un correo de mentira y la contraseña «password», que sirve para desarrollar
// y no para una tienda en pie; y el backoffice no tiene pantalla para cambiar
// credenciales, así que sin esto nadie puede administrar lo que se despliega.
type CreateUser struct {
	name         string
	email        string
	passwordFile string
	admin        bool
	scope        string
}

func (*CreateUser) Name() string        { return "user:create" }
func (*CreateUser) Description() string { return "Create a user who can sign in to the backoffice" }

func (u *CreateUser) Flags(flags *flag.FlagSet) {
	flags.StringVar(&u.name, "name", "", "How the user is called, instead of asking")
	flags.StringVar(&u.email, "email", "", "The `email` the user signs in with, instead of asking")
	// La contraseña va en un archivo y no en una bandera porque los argumentos de
	// un proceso los lee cualquiera con un ps, y el intérprete los recuerda.
	flags.StringVar(&u.passwordFile, "password-file", "", "Read the password from this `file`, instead of asking")
	flags.BoolVar(&u.admin, "admin", true, "Whether the user administers the store")
	flags.StringVar(&u.scope, "scope", models.AdminScopeAll, "Backoffice scope: all, apparel, toys, bazar, perfumes, salon, or salon_cashier")
}

// Run pregunta lo que no venga en una bandera. Sin terminal —un despliegue, un
// script— preguntar es imposible, así que ahí las banderas son el único camino.
func (u *CreateUser) Run(ctx context.Context, c *console.Console) error {
	name, err := u.chooseName(ctx, c)
	if err != nil {
		return err
	}

	email, err := u.chooseEmail(ctx, c)
	if err != nil {
		return err
	}

	password, err := choosePassword(ctx, c, u.passwordFile)
	if err != nil {
		return err
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	var adminScope *string
	if u.admin {
		scope := strings.TrimSpace(u.scope)
		if scope == "" {
			scope = models.AdminScopeAll
		}
		if !slices.Contains(models.ValidAdminScopes, scope) {
			return fmt.Errorf("alcance no válido %q (usa %s)", scope, strings.Join(models.ValidAdminScopes, ", "))
		}
		adminScope = &scope
	}

	// El correo queda verificado porque esta persona no recibe el enlace: la crea
	// quien tiene acceso al servidor, que es prueba de sobra.
	now := date.Now(ctx)
	user := models.User{
		Name:            name,
		Email:           email,
		Password:        hashed,
		EmailVerifiedAt: &now,
		IsAdmin:         u.admin,
		AdminScope:      adminScope,
	}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	c.Successf("%s ya puede entrar con %s.", user.Name, user.Email)

	return nil
}

func (u *CreateUser) chooseName(ctx context.Context, c *console.Console) (string, error) {
	if u.name != "" {
		return u.name, nil
	}

	return c.Ask(ctx, "¿Cómo se llama?", console.Required())
}

func (u *CreateUser) chooseEmail(ctx context.Context, c *console.Console) (string, error) {
	for {
		email := u.email
		if email == "" {
			answer, err := c.Ask(ctx, "¿Con qué correo entra?", console.Required())
			if err != nil {
				return "", err
			}
			email = answer
		}

		email = strings.ToLower(strings.TrimSpace(email))

		problem, err := unusable(ctx, email)
		if err != nil {
			return "", err
		}
		if problem == "" {
			return email, nil
		}

		// Con la bandera puesta no hay a quién volver a preguntarle.
		if u.email != "" {
			return "", errors.New(problem)
		}
		c.Warn(problem)
	}
}

// unusable describe por qué un correo no sirve, o devuelve una cadena vacía si
// sirve. Es texto y no un error porque también se le muestra a quien pregunta.
func unusable(ctx context.Context, email string) (string, error) {
	if !strings.Contains(email, "@") {
		return fmt.Sprintf("%s no parece un correo.", email), nil
	}

	taken, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx)
	if err != nil {
		return "", err
	}
	if taken {
		return fmt.Sprintf("Ya hay alguien con %s.", email), nil
	}

	return "", nil
}

func choosePassword(ctx context.Context, c *console.Console, file string) (string, error) {
	if file != "" {
		return readPassword(file)
	}

	for {
		password, err := c.Secret(ctx, "Contraseña", console.Required())
		if err != nil {
			return "", err
		}
		if len(password) < minPassword {
			c.Warnf("La contraseña debe tener al menos %d caracteres.", minPassword)

			continue
		}

		again, err := c.Secret(ctx, "Otra vez, para confirmar")
		if err != nil {
			return "", err
		}
		if password != again {
			c.Warn("Las dos no coinciden.")

			continue
		}

		return password, nil
	}
}

// readPassword toma la primera línea del archivo, para que un editor que deja un
// salto de línea al final no cambie la contraseña sin que nadie se dé cuenta.
func readPassword(file string) (string, error) {
	contents, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}

	password, _, _ := strings.Cut(strings.TrimRight(string(contents), "\r\n"), "\n")
	if len(password) < minPassword {
		return "", fmt.Errorf("la contraseña de %s debe tener al menos %d caracteres", file, minPassword)
	}

	return password, nil
}

// ChangePassword le pone una contraseña nueva a una cuenta que ya existe, porque
// el backoffice no tiene pantalla para cambiarla. Cierra las sesiones que esa
// cuenta tenía abiertas: si la anterior se filtró, quien la usó queda afuera.
type ChangePassword struct {
	email        string
	passwordFile string
}

func (*ChangePassword) Name() string        { return "user:password" }
func (*ChangePassword) Description() string { return "Set a new password for an existing user" }

func (p *ChangePassword) Flags(flags *flag.FlagSet) {
	flags.StringVar(&p.email, "email", "", "The `email` of the user, instead of asking")
	flags.StringVar(&p.passwordFile, "password-file", "", "Read the password from this `file`, instead of asking")
}

func (p *ChangePassword) Run(ctx context.Context, c *console.Console) error {
	email := p.email
	if email == "" {
		answer, err := c.Ask(ctx, "¿Correo de la cuenta?", console.Required())
		if err != nil {
			return err
		}
		email = answer
	}
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return fmt.Errorf("no hay nadie con %s", email)
		}

		return err
	}

	password, err := choosePassword(ctx, c, p.passwordFile)
	if err != nil {
		return err
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	user.Password = hashed
	if err := model.Save(ctx, &user); err != nil {
		return err
	}

	if session := config.From(ctx).Session; session.Driver == "database" {
		if _, err := db.Table(cmp.Or(session.Table, "sessions")).WhereEq("user_id", user.ID).Delete(ctx); err != nil {
			return err
		}
	}

	c.Successf("%s ya entra con la contraseña nueva.", user.Email)

	return nil
}
