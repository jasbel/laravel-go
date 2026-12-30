// El paquete acquirer habla con el banco o el agregador que cobra por QR.
package acquirer

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"time"

	"go.laravel.com/numeric"
)

// ErrNotFound significa que el adquirente no tiene ningún cobro con esa referencia.
var ErrNotFound = errors.New("acquirer: no se encontró el cobro")

type State string

const (
	Pending  State = "pending"
	Paid     State = "paid"
	Rejected State = "rejected"
)

// Charge es un QR que el cliente puede escanear para pagar un pedido.
type Charge struct {
	// Reference es el id del cobro en el adquirente, con el que se le pregunta después.
	Reference string
	// Payload es el texto a codificar en la imagen del QR.
	Payload   string
	Amount    numeric.Decimal
	Currency  string
	Order     string
	ExpiresAt time.Time
}

type ChargeStatus struct {
	State      State
	AmountPaid numeric.Decimal
	// Currency es la moneda en que pagaron, o vacía si el adquirente no la dice.
	Currency string
	Reason   string
}

// Receipt es un cobro por QR que el banco da por recibido en un día.
type Receipt struct {
	Reference     string          `json:"reference"`
	TransactionID string          `json:"transaction_id"`
	Date          string          `json:"date"`
	Time          string          `json:"time"`
	Currency      string          `json:"currency"`
	Amount        numeric.Decimal `json:"amount"`
	Sender        string          `json:"sender"`
	SenderAccount string          `json:"sender_account"`
	Description   string          `json:"description"`
}

// Statement es el extracto de la cuenta que recibe los cobros. Solo lo ofrece
// un banco de verdad: el sandbox no tiene cuenta.
type Statement interface {
	Movements(ctx context.Context, from, to time.Time) (Account, error)
}

type Account struct {
	Currency  string          `json:"currency"`
	Balance   numeric.Decimal `json:"balance"`
	Available numeric.Decimal `json:"available"`
	Movements []Movement      `json:"movements"`
}

// Movement lleva el monto con signo: negativo es un débito.
type Movement struct {
	ID          int64           `json:"id"`
	Date        string          `json:"date"`
	Time        string          `json:"time"`
	Amount      numeric.Decimal `json:"amount"`
	Description string          `json:"description"`
	Note        string          `json:"note"`
}

// Provider es lo que todo adquirente (un banco o un agregador) le ofrece a la tienda.
type Provider interface {
	Create(ctx context.Context, charge Charge) (Charge, error)
	Status(ctx context.Context, reference string) (ChargeStatus, error)
	// Cancel anula un QR para que nadie más pueda pagarlo. Falla si ya se pagó.
	Cancel(ctx context.Context, reference string) error
	PaidOn(ctx context.Context, day time.Time) ([]Receipt, error)
}

// Sandbox es un adquirente que vive en memoria, para desarrollo y pruebas.
// Sus cobros se pierden cuando la aplicación se reinicia.
type Sandbox struct {
	mu      sync.Mutex
	charges map[string]*sandboxCharge
}

type sandboxCharge struct {
	charge Charge
	status ChargeStatus
	paidAt time.Time
}

func NewSandbox() *Sandbox {
	return &Sandbox{charges: map[string]*sandboxCharge{}}
}

func (s *Sandbox) Create(_ context.Context, charge Charge) (Charge, error) {
	charge.Reference = "SBX" + rand.Text()[:10]
	charge.Payload = fmt.Sprintf("SANDBOX-QR|%s|%s|%s|%s", charge.Reference, charge.Order, charge.Amount, charge.Currency)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.charges[charge.Reference] = &sandboxCharge{charge: charge, status: ChargeStatus{State: Pending}}

	return charge, nil
}

func (s *Sandbox) Status(_ context.Context, reference string) (ChargeStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	found, ok := s.charges[reference]
	if !ok {
		return ChargeStatus{}, ErrNotFound
	}

	return found.status, nil
}

// Pay simula al cliente escaneando el QR y transfiriendo el monto desde la app de su banco.
func (s *Sandbox) Pay(reference string, amount numeric.Decimal) error {
	return s.update(reference, ChargeStatus{State: Paid, AmountPaid: amount})
}

func (s *Sandbox) Cancel(_ context.Context, reference string) error {
	return s.update(reference, ChargeStatus{State: Rejected, Reason: "QR anulado."})
}

func (s *Sandbox) PaidOn(_ context.Context, day time.Time) ([]Receipt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	receipts := []Receipt{}
	for reference, found := range s.charges {
		paidAt := found.paidAt.In(day.Location())
		if found.status.State != Paid || paidAt.Format(time.DateOnly) != day.Format(time.DateOnly) {
			continue
		}
		receipts = append(receipts, Receipt{
			Reference: reference,
			Date:      paidAt.Format(time.DateOnly),
			Time:      paidAt.Format(time.TimeOnly),
			Currency:  found.charge.Currency,
			Amount:    found.status.AmountPaid,
		})
	}

	return receipts, nil
}

// Reject simula al banco rechazando el cobro.
func (s *Sandbox) Reject(reference, reason string) error {
	return s.update(reference, ChargeStatus{State: Rejected, Reason: reason})
}

func (s *Sandbox) update(reference string, status ChargeStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	found, ok := s.charges[reference]
	if !ok {
		return ErrNotFound
	}
	if found.status.State != Pending {
		return fmt.Errorf("acquirer: el cobro %s del sandbox ya está %s", reference, found.status.State)
	}

	found.status = status
	if status.State == Paid {
		found.paidAt = time.Now()
	}

	return nil
}
