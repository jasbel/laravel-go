package mails

import (
	"go.laravel.com/mail"

	"app/models"
)

// VerifyEmail welcomes a new customer and asks them to confirm their address.
// Until they do, the account works for buying, but it can't claim the orders
// the same address placed as a guest.
type VerifyEmail struct {
	User models.User
	Link string
}

func (m VerifyEmail) Build() mail.Message {
	return mail.Message{
		To:      []mail.Address{m.User.MailAddress()},
		Subject: "Confirma tu correo",
		View:    "mails.verify-email",
		Data:    m,
	}
}

// ResetPassword carries the link that lets a customer choose a new password.
type ResetPassword struct {
	User models.User
	Link string
}

func (m ResetPassword) Build() mail.Message {
	return mail.Message{
		To:      []mail.Address{m.User.MailAddress()},
		Subject: "Recupera tu contraseña",
		View:    "mails.reset-password",
		Data:    m,
	}
}
