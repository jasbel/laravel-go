package models

import "time"

const (
	AuditSalonCorrection = "salon_correction"
	AuditSalonImport     = "salon_import"
	AuditSalonSaleVoid   = "salon_sale_void"
	AuditSalonReschedule = "salon_reschedule"

	AuditSubjectSalonAppointment = "salon_appointment"
	AuditSubjectSalonImport      = "salon_import"
	AuditSubjectSalonSale        = "salon_sale"
)

// AuditLog es una línea de la bitácora: un cambio hecho sobre algo que ya había
// entrado a las cuentas. No se edita ni se borra; Before y After son JSON.
type AuditLog struct {
	ID           int64      `json:"id"`
	UserID       *int64     `json:"user_id"`
	UserName     string     `json:"user_name"`
	UserEmail    string     `json:"user_email"`
	UserScope    *string    `json:"user_scope"`
	Action       string     `json:"action"`
	SubjectType  string     `json:"subject_type"`
	SubjectID    int64      `json:"subject_id"`
	SubjectLabel string     `json:"subject_label"`
	Reason       string     `json:"reason"`
	Before       string     `json:"before"`
	After        string     `json:"after"`
	IPAddress    *string    `json:"ip_address"`
	UserAgent    *string    `json:"user_agent"`
	CreatedAt    *time.Time `json:"created_at"`
}
