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
	Reason     string
}

// Provider es lo que todo adquirente (un banco o un agregador) le ofrece a la tienda.
type Provider interface {
	Create(ctx context.Context, charge Charge) (Charge, error)
	Status(ctx context.Context, reference string) (ChargeStatus, error)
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

	return nil
}
