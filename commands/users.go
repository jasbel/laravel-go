package commands

import (
	"context"
	"flag"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// CreateUser abre el backoffice a una persona. El seeder «admin» deja un usuario
// con un correo de mentira y la contraseña «password», que sirve para desarrollar
// y no para una tienda en pie; y el backoffice no tiene pantalla para cambiar
// credenciales, así que sin esto nadie puede administrar lo que se despliega.
type CreateUser struct {
	admin bool
}

func (*CreateUser) Name() string        { return "user:create" }
func (*CreateUser) Description() string { return "Create a user who can sign in to the backoffice" }

func (u *CreateUser) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&u.admin, "admin", true, "Whether the user administers the store")
}

// Run pregunta en vez de recibir banderas: así la contraseña no queda en el
// historial del intérprete ni en la lista de procesos del servidor.
func (u *CreateUser) Run(ctx context.Context, c *console.Console) error {
	name, err := c.Ask(ctx, "¿Cómo se llama?", console.Required())
	if err != nil {
		return err
	}

	email, err := u.askEmail(ctx, c)
	if err != nil {
		return err
	}

	password, err := u.askPassword(ctx, c)
	if err != nil {
		return err
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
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
	}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	c.Successf("%s ya puede entrar con %s.", user.Name, user.Email)

	return nil
}

func (u *CreateUser) askEmail(ctx context.Context, c *console.Console) (string, error) {
	for {
		email, err := c.Ask(ctx, "¿Con qué correo entra?", console.Required())
		if err != nil {
			return "", err
		}

		email = strings.ToLower(email)
		if !strings.Contains(email, "@") {
			c.Warnf("%s no parece un correo.", email)

			continue
		}

		taken, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx)
		if err != nil {
			return "", err
		}
		if taken {
			c.Warnf("Ya hay alguien con %s.", email)

			continue
		}

		return email, nil
	}
}

func (u *CreateUser) askPassword(ctx context.Context, c *console.Console) (string, error) {
	for {
		password, err := c.Secret(ctx, "Contraseña", console.Required())
		if err != nil {
			return "", err
		}
		if len(password) < 8 {
			c.Warn("La contraseña debe tener al menos 8 caracteres.")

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
