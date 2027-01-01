package models

import (
	"math"
	"strings"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v3/errors"
)

// ValidateForWrite checks a complete, live income, expense or transfer before
// a diff write. It requires nonblank IDs, positive user and instrument IDs,
// creation and change timestamps in Unix seconds and a YYYY-MM-DD date.
// A single account uses one instrument and has exactly one positive amount.
// A transfer has two positive amounts, which may differ.
//
// The check is local. It cannot verify ID ownership, account types or exchange
// rates. Use Sync directly for deletions and other unsupported shapes. Decoding,
// suggestions and Sync never invoke this check implicitly.
func (tx *Transaction) ValidateForWrite() error {
	switch {
	case tx == nil:
		return invalidTransaction("transaction is required")
	case tx.Deleted:
		return invalidTransaction("deleted must be false")
	case strings.TrimSpace(tx.ID) == "":
		return invalidTransaction("id is required")
	case tx.User <= 0:
		return invalidTransaction("user must be positive")
	case strings.TrimSpace(tx.IncomeAccount) == "":
		return invalidTransaction("incomeAccount is required")
	case tx.OutcomeAccount == nil || strings.TrimSpace(*tx.OutcomeAccount) == "":
		return invalidTransaction("outcomeAccount is required")
	case tx.IncomeInstrument <= 0:
		return invalidTransaction("incomeInstrument must be positive")
	case tx.OutcomeInstrument <= 0:
		return invalidTransaction("outcomeInstrument must be positive")
	case tx.Created <= 0:
		return invalidTransaction("created must be positive")
	case tx.Changed < tx.Created:
		return invalidTransaction("changed must be at least created")
	}
	if date, err := time.Parse(time.DateOnly, tx.Date); err != nil || date.Year() == 0 {
		return invalidTransaction("date must be a valid YYYY-MM-DD date")
	}

	for _, field := range []struct {
		name   string
		amount float64
	}{
		{"income", tx.Income}, {"outcome", tx.Outcome},
		{"opIncome", tx.OpIncome}, {"opOutcome", tx.OpOutcome},
	} {
		if field.amount != 0 && !positiveAmount(field.amount) {
			return invalidTransaction(field.name + " must be finite and non-negative")
		}
	}
	if tx.IncomeAccount == *tx.OutcomeAccount {
		if tx.IncomeInstrument != tx.OutcomeInstrument {
			return invalidTransaction("incomeInstrument and outcomeInstrument must match for one account")
		}
		if (tx.Income == 0) == (tx.Outcome == 0) {
			return invalidTransaction("exactly one of income and outcome must be positive for one account")
		}
	} else if tx.Income == 0 {
		return invalidTransaction("income must be positive for a transfer")
	} else if tx.Outcome == 0 {
		return invalidTransaction("outcome must be positive for a transfer")
	}

	if !validOpInstrument(tx.OpIncome, tx.OpIncomeInstrument) {
		return invalidTransaction("opIncomeInstrument must be positive when supplied or opIncome is positive")
	}
	if !validOpInstrument(tx.OpOutcome, tx.OpOutcomeInstrument) {
		return invalidTransaction("opOutcomeInstrument must be positive when supplied or opOutcome is positive")
	}
	for _, id := range tx.Tag {
		if strings.TrimSpace(id) == "" {
			return invalidTransaction("tag contains an empty ID")
		}
	}
	if tx.Latitude != nil && (math.IsNaN(*tx.Latitude) || math.IsInf(*tx.Latitude, 0)) {
		return invalidTransaction("latitude must be finite")
	}
	if tx.Longitude != nil && (math.IsNaN(*tx.Longitude) || math.IsInf(*tx.Longitude, 0)) {
		return invalidTransaction("longitude must be finite")
	}
	return nil
}

func validOpInstrument(amount float64, id *int) bool {
	if id == nil {
		return amount == 0
	}
	return *id > 0
}

func invalidTransaction(message string) error {
	return errors.New(errors.ErrInvalidRequest, "invalid transaction: "+message, nil)
}
