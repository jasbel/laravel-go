package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/mailtest"

	"app/actions"
	"app/mails"
	"app/tests"
)

// verificationLink is the link of the last verification email, which stands in
// for the click the customer gives it in their inbox.
func verificationLink(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()

	queued := emails.Queued[mails.VerifyEmail]()
	if len(queued) == 0 {
		t.Fatal("la tienda no encoló ningún correo de verificación")
	}

	return queued[len(queued)-1].Mailable.Link
}

func TestTheSignedLinkVerifiesTheEmailAndClaimsTheGuestOrders(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	variant := shirt(client)

	// El pedido existe antes de la cuenta, como el de quien compró y se registró después.
	guest := placeOrderFor(client, "ana@example.com", actions.Line{VariantID: variant.ID, Quantity: 1})
	other := placeOrderFor(client, "otra@example.com", actions.Line{VariantID: variant.ID, Quantity: 1})
	session := register(client, "ana@example.com")

	if storedOrder(t, client, guest.Order.ID).UserID != nil {
		t.Fatal("registrarse reclamó el pedido antes de verificar el correo")
	}

	client.Get(verificationLink(t, emails)).AssertRedirectContains("/cuenta?verificado=1")

	if user := storedUser(t, client, "ana@example.com"); !user.IsVerified() {
		t.Error("el enlace no marcó el correo como verificado")
	}
	if claimed := storedOrder(t, client, guest.Order.ID); claimed.UserID == nil {
		t.Error("el pedido de invitado no pasó a la cuenta")
	}
	if foreign := storedOrder(t, client, other.Order.ID); foreign.UserID != nil {
		t.Error("la cuenta reclamó un pedido de otro correo")
	}

	asAccount(client, session).GetJSON("/api/account").AssertOK().AssertJSONPath("verified", true)
}

func TestATamperedVerificationLinkIsRefused(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	register(client, "ana@example.com")

	link := verificationLink(t, emails)

	client.Get(strings.Replace(link, "signature=", "signature=00", 1)).AssertForbidden()
	client.Get(strings.Replace(link, "/cuenta/verificar/1/", "/cuenta/verificar/1/0000", 1)).AssertForbidden()

	if user := storedUser(t, client, "ana@example.com"); user.IsVerified() {
		t.Error("un enlace alterado verificó la cuenta")
	}
}

func TestAskingForTheVerificationAgain(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	session := register(client, "ana@example.com")

	asAccount(client, session).PostJSON("/api/account/verification", nil).AssertOK()
	emails.AssertQueuedTimes[mails.VerifyEmail](2)

	client.Get(verificationLink(t, emails)).AssertRedirectContains("/cuenta")

	// Una cuenta ya verificada no vuelve a pedir nada.
	asAccount(client, session).PostJSON("/api/account/verification", nil).AssertNoContent()
	emails.AssertQueuedTimes[mails.VerifyEmail](2)
}
