package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/models"
)

// VerificationLifetime is how long the link of the welcome email works.
const VerificationLifetime = 48 * time.Hour

// Account is what the storefront asks a customer for when they register.
type Account struct {
	Name     string
	LastName string
	Email    string
	Password string
	Phone    string
	City     string
	CI       *string
}

// Register creates the customer's account, opens the session of the browser
// that registered it, and sends the email that verifies the address.
func Register(ctx context.Context, account Account, device string) (models.User, string, error) {
	password, err := hash.Make(ctx, account.Password)
	if err != nil {
		return models.User{}, "", err
	}

	user := models.User{
		Name:     account.Name,
		LastName: &account.LastName,
		Email:    account.Email,
		Password: password,
		Phone:    &account.Phone,
		City:     &account.City,
		CI:       account.CI,
	}
	if err := model.Create(ctx, &user); err != nil {
		return models.User{}, "", err
	}

	token, err := StartSession(ctx, &user, device)
	if err != nil {
		return models.User{}, "", err
	}

	SendVerification(ctx, &user)

	return user, token, nil
}

// StartSession hands one browser the token it authenticates with from now on.
// Only the hash of that token is stored, so this is the single chance to read it.
func StartSession(ctx context.Context, user *models.User, device string) (string, error) {
	session, token := models.NewAccessToken(user, device, date.Now(ctx))
	if err := model.Create(ctx, &session); err != nil {
		return "", err
	}

	return token, nil
}

// EndSession forgets one browser's token, which signs that browser out and
// leaves the customer's other devices alone.
func EndSession(ctx context.Context, session *models.AccessToken) error {
	return model.Delete(ctx, session)
}

// EndSessions signs the customer out of every browser, which is what a password
// they just reset has to mean.
func EndSessions(ctx context.Context, user *models.User) error {
	_, err := model.Query[models.AccessToken]().WhereEq("user_id", user.ID).Delete(ctx)

	return err
}

// PruneTokens forgets the sessions that already expired, which authenticate
// nobody, so the table doesn't grow forever.
func PruneTokens(ctx context.Context) (int64, error) {
	return model.Query[models.AccessToken]().WhereLt("expires_at", date.Now(ctx)).Delete(ctx)
}

// VerifyEmail records that the customer owns the address, and only then claims
// the orders they placed as a guest with it.
func VerifyEmail(ctx context.Context, user *models.User) error {
	if user.IsVerified() {
		return nil
	}

	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, user, db.Values{"email_verified_at": now}); err != nil {
			return err
		}

		return claimOrders(ctx, user)
	})
}

// claimOrders gives the customer the guest orders placed with their address.
// Only a verified address may claim them: otherwise anyone would take another
// person's orders by registering with their email. Orders bought without an
// address belong to nobody and are never claimed.
func claimOrders(ctx context.Context, user *models.User) error {
	if user.Email == "" {
		return nil
	}

	_, err := model.Query[models.Order]().
		WhereEq("customer_email", user.Email).
		WhereNull("user_id").
		Update(ctx, db.Values{"user_id": user.ID})

	return err
}

// VerificationLink is the signed link the verification email carries. It names
// the address it was sent to, so changing the email retires the links already out.
func VerificationLink(ctx context.Context, user *models.User) (string, error) {
	return urls.TemporarySignedRoute(ctx, "verification.customer", VerificationLifetime,
		"user", user.ID, "hash", user.VerificationHash())
}

// Device names the session of a browser from the User-Agent it introduced
// itself with, so the customer can tell their devices apart. The order matters:
// every Chromium browser claims to be Chrome and Safari too.
func Device(agent string) string {
	browsers := [][2]string{{"Edg/", "Edge"}, {"OPR/", "Opera"}, {"Firefox/", "Firefox"}, {"Chrome/", "Chrome"}, {"Safari/", "Safari"}}
	systems := [][2]string{{"Android", "Android"}, {"iPhone", "iPhone"}, {"iPad", "iPad"}, {"Windows", "Windows"}, {"Macintosh", "Mac"}, {"Linux", "Linux"}}

	browser, system := firstOf(agent, browsers), firstOf(agent, systems)
	switch {
	case browser == "" && system == "":
		return "Un navegador"
	case system == "":
		return browser
	case browser == "":
		return system
	}

	return fmt.Sprintf("%s en %s", browser, system)
}

func firstOf(agent string, marks [][2]string) string {
	for _, mark := range marks {
		if strings.Contains(agent, mark[0]) {
			return mark[1]
		}
	}

	return ""
}
