package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	LastName        *string    `json:"last_name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	IsAdmin         bool       `json:"is_admin" db:"is_admin"`
	AdminScope      *string    `json:"admin_scope"`
	Phone           *string    `json:"phone"`
	City            *string    `json:"city"`
	CI              *string    `json:"ci" db:"ci"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// Cities are the places the store delivers to, which a customer picks from when
// they register.
var Cities = []string{
	"La Paz",
	"El Alto",
	"Santa Cruz de la Sierra",
	"Cochabamba",
	"Sucre",
	"Oruro",
	"Potosí",
	"Tarija",
	"Trinidad",
	"Cobija",
	"Otra",
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// FullName joins the given names with the family names, which only customers have.
func (u User) FullName() string {
	if u.LastName == nil || *u.LastName == "" {
		return u.Name
	}

	return strings.TrimSpace(u.Name + " " + *u.LastName)
}

// MailAddress is where the password resets and the verification links go.
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.FullName(), Email: u.Email}
}

func (u *User) IsVerified() bool {
	return u.EmailVerifiedAt != nil
}

// VerificationHash travels in the verification link, so a link sent to an old
// address stops working once the customer changes their email.
func (u User) VerificationHash() string {
	return HashToken(u.Email)[:32]
}

// EffectiveAdminScope devuelve el alcance del usuario en el backoffice. Un
// administrador sin alcance explícito hereda acceso total para mantener
// compatibilidad con las cuentas ya creadas.
func (u *User) EffectiveAdminScope() string {
	if u == nil || !u.IsAdmin {
		return ""
	}
	if u.AdminScope == nil || *u.AdminScope == "" {
		return AdminScopeAll
	}

	return *u.AdminScope
}

func (u *User) CanAccessSection(section StoreSection) bool {
	switch u.EffectiveAdminScope() {
	case AdminScopeAll:
		return true
	case AdminScopeApparel:
		return section == SectionApparel || section == SectionToys || section == SectionBazar
	case AdminScopeToys:
		return section == SectionToys
	case AdminScopeBazar:
		return section == SectionBazar
	case AdminScopePerfumes:
		return section == SectionPerfumes
	case AdminScopeSalon, AdminScopeSalonCashier:
		return section == SectionSalon
	default:
		return false
	}
}

func (u *User) IsPerfumesOnly() bool {
	return u.EffectiveAdminScope() == AdminScopePerfumes
}

func (u *User) IsSalonOnly() bool {
	scope := u.EffectiveAdminScope()

	return scope == AdminScopeSalon || scope == AdminScopeSalonCashier
}

func (u *User) IsSalonCashier() bool {
	return u.EffectiveAdminScope() == AdminScopeSalonCashier
}

// ScopedMainSection devuelve la única sección de la tienda principal que puede
// administrar un usuario con alcance limitado (juguetes o Bazar USA), o vacío
// si tiene acceso a toda la tienda principal.
func (u *User) ScopedMainSection() StoreSection {
	switch u.EffectiveAdminScope() {
	case AdminScopeToys:
		return SectionToys
	case AdminScopeBazar:
		return SectionBazar
	default:
		return ""
	}
}

// ManageStore allows the actions of the backoffice, which only administrators use.
func ManageStore() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsAdmin {
			return auth.Deny("Solo los administradores pueden usar el panel.")
		}

		return nil
	}
}

// ManageEverything es del administrador general: lo que cambia a todos los
// negocios a la vez, como qué módulos tiene prendidos cada uno.
func ManageEverything() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.EffectiveAdminScope() != AdminScopeAll {
			return auth.Deny("Solo el administrador general puede cambiar los módulos.")
		}

		return nil
	}
}

// ManageSection restringe un grupo del backoffice a los administradores que
// tienen acceso a esa sección del negocio.
func ManageSection(section StoreSection) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.CanAccessSection(section) {
			return auth.Deny("No tienes permiso para entrar a esta sección del panel.")
		}

		return nil
	}
}

// ManageSalon es la parte del salón que es de la dueña y no de la caja: las
// comisiones, los servicios, las especialistas, los ajustes y las cuentas del mes.
func ManageSalon() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.CanAccessSection(SectionSalon) || user.IsSalonCashier() {
			return auth.Deny("Esta parte del salón es solo para la administradora.")
		}

		return nil
	}
}

// ManageMainStore restringe un grupo del backoffice a quienes administran la
// tienda principal: ropa, juguetes, Bazar USA o todas ellas.
func ManageMainStore() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.CanAccessSection(SectionApparel) && !user.CanAccessSection(SectionToys) && !user.CanAccessSection(SectionBazar) {
			return auth.Deny("No tienes permiso para entrar a esta sección del panel.")
		}

		return nil
	}
}
