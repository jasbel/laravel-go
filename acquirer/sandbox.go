// Package acquirer talks to the bank or aggregator that collects QR payments.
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

// ErrNotFound means the acquirer has no charge with that reference.
var ErrNotFound = errors.New("acquirer: charge not found")

type State string

const (
	Pending  State = "pending"
	Paid     State = "paid"
	Rejected State = "rejected"
)

// Charge is a QR the customer can scan to pay an order.
type Charge struct {
	// Reference is the acquirer's id for the charge, used to ask about it later.
	Reference string
	// Payload is the text to encode in the QR image.
	Payload   string
	Amount    numeric.Decimal
	Currency  string
	Order     string
	ExpiresAt time.Time
}

type ChargeStatus struct {
	State      State
	AmountPaid numeric.Decimal
	Reason     string
}

// Provider is what every acquirer (a bank or an aggregator) offers the store.
type Provider interface {
	Create(ctx context.Context, charge Charge) (Charge, error)
	Status(ctx context.Context, reference string) (ChargeStatus, error)
}

// Sandbox is an acquirer that lives in memory, for development and tests.
// Its charges are lost when the application restarts.
type Sandbox struct {
	mu      sync.Mutex
	charges map[string]*sandboxCharge
}

type sandboxCharge struct {
	charge Charge
	status ChargeStatus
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

// Pay simulates the customer scanning the QR and transferring the amount from their bank app.
func (s *Sandbox) Pay(reference string, amount numeric.Decimal) error {
	return s.update(reference, ChargeStatus{State: Paid, AmountPaid: amount})
}

// Reject simulates the bank declining the charge.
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
		return fmt.Errorf("acquirer: sandbox charge %s is already %s", reference, found.status.State)
	}

	found.status = status

	return nil
}
