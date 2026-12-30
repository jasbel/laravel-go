package acquirer

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"
	"go.laravel.com/numeric"
)

// Baneco cobra por QR con la API «QR Simple» del Banco Económico. El QR que
// entrega es el interbancario, así que el cliente lo paga desde la app del
// banco que ya tenga.
//
// Cada llamada lleva un token que el endpoint de autenticación concede por
// media hora. El token queda en caché y se renueva un minuto antes de vencer,
// así que el proveedor se puede compartir entre goroutines.
//
// El banco entrega la llave AES con la que viajan cifradas las credenciales, y
// bloquea al usuario de la API tras unos pocos intentos fallidos: nunca
// apuntar esto al banco con una contraseña de relleno...
type Baneco struct {
	// Client habla con el gateway que el banco dio a la tienda.
	Client *httpclient.Client
	// Username y Password son del usuario de la API que creó el banco.
	Username string
	Password string
	// Account es la cuenta en bolivianos de la tienda que recibe el dinero, la
	// que el banco llama accountCredit.
	Account string
	// AESKey es la llave de 32 caracteres del banco, que cifra Password y Account.
	AESKey string
	// Branch es la sucursal de la tienda en el banco (branchCode), si tiene una.
	Branch string
	// TokenLifetime es lo que dura un token, porque el banco no lo dice en su respuesta.
	TokenLifetime time.Duration

	mu      sync.Mutex
	token   string
	expires time.Time
}

// El banco informa un QR como pendiente, cobrado o anulado.
const (
	banecoPending  = 0
	banecoPaid     = 1
	banecoAnnulled = 9
)

type banecoToken struct {
	Token   string `json:"token"`
	Message string `json:"message"`
}

type banecoQR struct {
	QRID    string `json:"qrId"`
	QRImage string `json:"qrImage"`
	Message string `json:"message"`
}

type banecoAnswer struct {
	Code    int    `json:"responseCode"`
	Message string `json:"message"`
}

type banecoPaidList struct {
	banecoAnswer
	Payments []banecoPaidQR `json:"paymentList"`
}

type banecoStatement struct {
	banecoAnswer
	Header struct {
		Currency  string          `json:"currency"`
		Balance   numeric.Decimal `json:"balance"`
		Available numeric.Decimal `json:"balanceAvailable"`
	} `json:"accountHeader"`
	Details []struct {
		ID          int64           `json:"transactionId"`
		Date        string          `json:"date"`
		Time        string          `json:"time"`
		Amount      numeric.Decimal `json:"amount"`
		Description string          `json:"description"`
		Note        string          `json:"clienteNote"`
	} `json:"accountDetailList"`
}

type banecoStatus struct {
	Code     int            `json:"responseCode"`
	Status   int            `json:"statusQrCode"`
	Payments banecoPayments `json:"payment"`
	Message  string         `json:"message"`
}

// banecoPayments es el «payment» de statusQR, que el documento del banco
// describe como un objeto y muestra como una lista: se aceptan los dos.
type banecoPayments []banecoPaidQR

func (p *banecoPayments) UnmarshalJSON(data []byte) error {
	if trimmed := bytes.TrimSpace(data); len(trimmed) > 0 && trimmed[0] == '{' {
		var one banecoPaidQR
		if err := json.Unmarshal(trimmed, &one); err != nil {
			return err
		}
		*p = banecoPayments{one}

		return nil
	}

	var many []banecoPaidQR
	if err := json.Unmarshal(data, &many); err != nil {
		return err
	}
	*p = many

	return nil
}

type banecoPaidQR struct {
	QRID          string          `json:"qrId"`
	TransactionID string          `json:"transactionId"`
	Amount        numeric.Decimal `json:"amount"`
	Currency      string          `json:"currency"`
	Date          string          `json:"paymentDate"`
	Time          string          `json:"paymentTime"`
	Sender        string          `json:"senderName"`
	SenderAccount string          `json:"senderAccount"`
	Description   string          `json:"description"`
}

// Create le pide al banco un QR que el cliente pueda escanear. La referencia
// que devuelve es el qrId del banco, que es el que espera Status, y el payload
// es la imagen misma del QR: un PNG en base64 envuelto como data URI para que
// la página de pago lo muestre directamente.
//
// El banco recibe una fecha de vencimiento, no un instante, así que mantiene
// el QR pagable hasta el final del día diga lo que diga el cobro. El plazo que
// ve el cliente es el de la tienda, y Reconcile acredita un pago tardío igual...
func (b *Baneco) Create(ctx context.Context, charge Charge) (Charge, error) {
	if err := b.configured(); err != nil {
		return Charge{}, err
	}

	account, err := b.encrypt(b.Account)
	if err != nil {
		return Charge{}, err
	}

	body := map[string]any{
		"transactionId": charge.Order,
		"accountCredit": account,
		"currency":      charge.Currency,
		"amount":        json.Number(charge.Amount.Round(2).String()),
		"description":   fmt.Sprintf("Pedido %s", charge.Order),
		"dueDate":       charge.ExpiresAt.Format(time.DateOnly),
		"singleUse":     true,
		"modifyAmount":  false,
	}
	// La sucursal es opcional: sin una, no se manda un código vacío.
	if b.Branch != "" {
		body["branchCode"] = b.Branch
	}

	generated, err := b.withToken(ctx, func(token string) (banecoQR, error) {
		return b.Client.
			Token(token).
			JSON(body).
			PostJSON[banecoQR](ctx, "/api/qrsimple/generateQR")
	})
	if err != nil {
		return Charge{}, fmt.Errorf("baneco: generando el QR del pedido %s: %w", charge.Order, err)
	}
	if generated.QRID == "" || generated.QRImage == "" {
		return Charge{}, fmt.Errorf("baneco: generando el QR del pedido %s: %s", charge.Order, said(generated.Message))
	}

	charge.Reference = generated.QRID
	charge.Payload = "data:image/png;base64," + generated.QRImage

	return charge, nil
}

// Status le pregunta al banco por un cobro. Un QR anulado rechaza el cobro,
// para que el cliente pida uno nuevo en vez de esperar a un QR muerto.
func (b *Baneco) Status(ctx context.Context, reference string) (ChargeStatus, error) {
	if err := b.configured(); err != nil {
		return ChargeStatus{}, err
	}

	asked, err := b.withToken(ctx, func(token string) (banecoStatus, error) {
		return b.Client.
			Token(token).
			URLParameters("qr", reference).
			GetJSON[banecoStatus](ctx, "/api/qrsimple/v2/statusQR/{qr}")
	})
	if err != nil {
		if failed, ok := errors.AsType[*httpclient.StatusError](err); ok && failed.Response.Status == http.StatusNotFound {
			return ChargeStatus{}, ErrNotFound
		}

		return ChargeStatus{}, fmt.Errorf("baneco: preguntando por el cobro %s: %w", reference, err)
	}

	// El banco informa sus errores dentro de un 200, donde statusQrCode queda
	// en cero y pasaría por pendiente.
	if asked.Code != 0 {
		return ChargeStatus{}, fmt.Errorf("baneco: preguntando por el cobro %s: %s", reference, said(asked.Message))
	}

	switch asked.Status {
	case banecoPaid:
		return ChargeStatus{State: Paid, AmountPaid: asked.collected(), Currency: asked.currency()}, nil
	case banecoAnnulled:
		return ChargeStatus{State: Rejected, Reason: asked.Message}, nil
	default:
		return ChargeStatus{State: Pending}, nil
	}
}

// Cancel anula el QR en el banco.
func (b *Baneco) Cancel(ctx context.Context, reference string) error {
	if err := b.configured(); err != nil {
		return err
	}

	answer, err := b.withToken(ctx, func(token string) (banecoAnswer, error) {
		return b.Client.
			Token(token).
			JSON(map[string]string{"qrId": reference}).
			DeleteJSON[banecoAnswer](ctx, "/api/qrsimple/cancelQR")
	})
	if err != nil {
		return fmt.Errorf("baneco: anulando el QR %s: %w", reference, err)
	}
	if answer.Code != 0 {
		return fmt.Errorf("baneco: anulando el QR %s: %s", reference, said(answer.Message))
	}

	return nil
}

// PaidOn lista los QR que el banco cobró en un día.
func (b *Baneco) PaidOn(ctx context.Context, day time.Time) ([]Receipt, error) {
	if err := b.configured(); err != nil {
		return nil, err
	}

	listed, err := b.withToken(ctx, func(token string) (banecoPaidList, error) {
		return b.Client.
			Token(token).
			URLParameters("day", day.Format("20060102")).
			GetJSON[banecoPaidList](ctx, "/api/qrsimple/v2/paidQR/{day}")
	})
	if err != nil {
		return nil, fmt.Errorf("baneco: listando los QR pagados: %w", err)
	}
	if listed.Code != 0 {
		return nil, fmt.Errorf("baneco: listando los QR pagados: %s", said(listed.Message))
	}

	receipts := make([]Receipt, 0, len(listed.Payments))
	for _, paid := range listed.Payments {
		// El banco manda la fecha con una hora en cero; la hora real va aparte.
		date, _, _ := strings.Cut(paid.Date, "T")
		receipts = append(receipts, Receipt{
			Reference:     paid.QRID,
			TransactionID: paid.TransactionID,
			Date:          date,
			Time:          paid.Time,
			Currency:      paid.Currency,
			Amount:        paid.Amount,
			Sender:        paid.Sender,
			SenderAccount: paid.SenderAccount,
			Description:   paid.Description,
		})
	}

	return receipts, nil
}

// Movements pide el extracto de la cuenta que recibe los cobros.
func (b *Baneco) Movements(ctx context.Context, from, to time.Time) (Account, error) {
	if err := b.configured(); err != nil {
		return Account{}, err
	}

	account, err := b.encrypt(b.Account)
	if err != nil {
		return Account{}, err
	}

	statement, err := b.withToken(ctx, func(token string) (banecoStatement, error) {
		return b.Client.
			Token(token).
			JSON(map[string]string{
				"accountCode": account,
				"startDate":   from.Format(time.DateOnly),
				"endDate":     to.Format(time.DateOnly),
			}).
			PostJSON[banecoStatement](ctx, "/api/accounts/queryMovements")
	})
	if err != nil {
		return Account{}, fmt.Errorf("baneco: consultando movimientos: %w", err)
	}
	if statement.Code != 0 {
		return Account{}, fmt.Errorf("baneco: consultando movimientos: %s", said(statement.Message))
	}

	movements := make([]Movement, 0, len(statement.Details))
	for _, detail := range statement.Details {
		movements = append(movements, Movement(detail))
	}

	return Account{
		Currency:  statement.Header.Currency,
		Balance:   statement.Header.Balance,
		Available: statement.Header.Available,
		Movements: movements,
	}, nil
}

// collected suma lo que el banco dice haber recibido. Un QR cobrado sin ningún
// pago detrás acredita cero, lo que manda el pago a una persona en vez de
// completar un pedido que la tienda nunca cobró...
func (s banecoStatus) collected() numeric.Decimal {
	var total numeric.Decimal
	for _, payment := range s.Payments {
		total = total.Add(payment.Amount)
	}

	return total.Round(2)
}

func (s banecoStatus) currency() string {
	if len(s.Payments) == 0 {
		return ""
	}

	return s.Payments[0].Currency
}

// withToken hace una llamada con el token en caché. Si el banco lo rechaza
// antes de tiempo, lo descarta y repite una vez con uno nuevo.
func (b *Baneco) withToken[T any](ctx context.Context, call func(token string) (T, error)) (T, error) {
	var none T

	token, err := b.accessToken(ctx)
	if err != nil {
		return none, err
	}

	answer, err := call(token)
	if failed, ok := errors.AsType[*httpclient.StatusError](err); !ok || failed.Response.Status != http.StatusUnauthorized {
		return answer, err
	}

	b.discard(token)
	if token, err = b.accessToken(ctx); err != nil {
		return none, err
	}

	return call(token)
}

// discard olvida un token, salvo que otra llamada ya lo haya renovado.
func (b *Baneco) discard(token string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.token == token {
		b.token = ""
	}
}

func (b *Baneco) configured() error {
	switch {
	case b.Username == "":
		return errors.New("baneco: falta QR_BANECO_USERNAME")
	case b.Password == "":
		return errors.New("baneco: falta QR_BANECO_PASSWORD")
	case b.Account == "":
		return errors.New("baneco: falta QR_BANECO_ACCOUNT")
	case len(b.AESKey) != 32:
		return errors.New("baneco: QR_BANECO_AES_KEY debe ser la llave de 32 caracteres del banco")
	}

	return nil
}

// accessToken devuelve el token en caché, y lo renueva cuando está por vencer.
func (b *Baneco) accessToken(ctx context.Context) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.token != "" && date.Now(ctx).Before(b.expires.Add(-time.Minute)) {
		return b.token, nil
	}

	// En la caché y no en memoria: la API y el planificador son procesos
	// distintos que entran con el mismo usuario del banco.
	refusal := b.refusalKey()
	refused, err := cache.Has(ctx, refusal)
	if err != nil {
		return "", fmt.Errorf("baneco: leyendo si el banco rechazó las credenciales: %w", err)
	}
	if refused {
		return "", errors.New("baneco: el banco rechazó las credenciales hace poco; no se reintenta para no bloquear al usuario")
	}

	password, err := b.encrypt(b.Password)
	if err != nil {
		return "", err
	}

	granted, err := b.Client.
		JSON(map[string]string{"userName": b.Username, "password": password}).
		PostJSON[banecoToken](ctx, "/api/authentication/authenticate")
	if err != nil {
		if failed, ok := errors.AsType[*httpclient.StatusError](err); ok && failed.Permanent() {
			rememberRefusal(ctx, refusal)
		}

		return "", fmt.Errorf("baneco: pidiendo un token al banco: %w", err)
	}
	if granted.Token == "" {
		rememberRefusal(ctx, refusal)

		return "", fmt.Errorf("baneco: el banco no concedió ningún token: %s", said(granted.Message))
	}

	b.token = granted.Token
	b.expires = date.Now(ctx).Add(b.lifetime())

	return b.token, nil
}

// loginPause es cuánto se espera después de que el banco rechaza las credenciales.
const loginPause = 15 * time.Minute

// refusalKey depende de las credenciales, para que corregirlas valga enseguida.
func (b *Baneco) refusalKey() string {
	sum := sha256.Sum256([]byte(b.Username + "\x00" + b.Password + "\x00" + b.AESKey))

	return fmt.Sprintf("baneco:login-refused:%x", sum[:8])
}

func rememberRefusal(ctx context.Context, key string) {
	if err := cache.Put(ctx, key, true, loginPause); err != nil {
		slog.ErrorContext(ctx, "No se pudo anotar que el banco rechazó las credenciales.", "error", err)
	}
}

func (b *Baneco) lifetime() time.Duration {
	if b.TokenLifetime <= 0 {
		return 30 * time.Minute
	}

	return b.TokenLifetime
}

// encrypt es el AES-256-CBC que el banco pide en los campos que recibe: un
// vector de inicialización aleatorio de 16 bytes, relleno PKCS#7, y el vector
// delante del texto cifrado, todo en base64.
func (b *Baneco) encrypt(value string) (string, error) {
	block, err := aes.NewCipher([]byte(b.AESKey))
	if err != nil {
		return "", fmt.Errorf("baneco: QR_BANECO_AES_KEY no sirve como llave: %w", err)
	}

	padding := aes.BlockSize - len(value)%aes.BlockSize
	padded := append([]byte(value), bytes.Repeat([]byte{byte(padding)}, padding)...)

	encrypted := make([]byte, aes.BlockSize+len(padded))
	iv := encrypted[:aes.BlockSize]
	if _, err := rand.Read(iv); err != nil {
		return "", err
	}
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(encrypted[aes.BlockSize:], padded)

	return base64.StdEncoding.EncodeToString(encrypted), nil
}

func said(message string) string {
	if message == "" {
		return "el banco no dijo por qué"
	}

	return message
}
