package models

// SuggestRequest supplies selected transaction fields to the suggest endpoint.
// Nil fields are omitted. Use a non-nil pointer to send a zero, false or empty
// string, and a non-nil empty slice to send an empty tag list.
type SuggestRequest struct {
	ID                  *string  `json:"id,omitempty"`
	User                *int     `json:"user,omitempty"`
	Date                *string  `json:"date,omitempty"`
	Income              *float64 `json:"income,omitempty"`
	Outcome             *float64 `json:"outcome,omitempty"`
	Changed             *int64   `json:"changed,omitempty"`
	IncomeInstrument    *int     `json:"incomeInstrument,omitempty"`
	OutcomeInstrument   *int     `json:"outcomeInstrument,omitempty"`
	Created             *int64   `json:"created,omitempty"`
	OriginalPayee       *string  `json:"originalPayee,omitempty"`
	Deleted             *bool    `json:"deleted,omitempty"`
	Viewed              *bool    `json:"viewed,omitempty"`
	Hold                *bool    `json:"hold,omitempty"`
	QRCode              *string  `json:"qrCode,omitempty"`
	Source              *string  `json:"source,omitempty"`
	IncomeAccount       *string  `json:"incomeAccount,omitempty"`
	OutcomeAccount      *string  `json:"outcomeAccount,omitempty"`
	Tag                 []string `json:"tag,omitzero"`
	Comment             *string  `json:"comment,omitempty"`
	Payee               *string  `json:"payee,omitempty"`
	OpIncome            *float64 `json:"opIncome,omitempty"`
	OpOutcome           *float64 `json:"opOutcome,omitempty"`
	OpIncomeInstrument  *int     `json:"opIncomeInstrument,omitempty"`
	OpOutcomeInstrument *int     `json:"opOutcomeInstrument,omitempty"`
	Latitude            *float64 `json:"latitude,omitempty"`
	Longitude           *float64 `json:"longitude,omitempty"`
	Merchant            *string  `json:"merchant,omitempty"`
	IncomeBankID        *string  `json:"incomeBankID,omitempty"`
	OutcomeBankID       *string  `json:"outcomeBankID,omitempty"`
	ReminderMarker      *string  `json:"reminderMarker,omitempty"`
}
