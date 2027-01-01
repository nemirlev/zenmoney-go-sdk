package models

import (
	"math"
	"strings"
)

// IsIncome reports whether a live transaction credits a single account.
// Nil, deleted and incomplete account pairs have no classification.
func (tx *Transaction) IsIncome() bool {
	return tx.hasAccounts() && tx.IncomeAccount == *tx.OutcomeAccount &&
		positiveAmount(tx.Income) && tx.Outcome == 0
}

// IsExpense reports whether a live transaction debits a single account.
func (tx *Transaction) IsExpense() bool {
	return tx.hasAccounts() && tx.IncomeAccount == *tx.OutcomeAccount &&
		tx.Income == 0 && positiveAmount(tx.Outcome)
}

// IsTransfer reports whether a live transaction moves positive amounts between
// distinct accounts. The amounts can use different instruments. A debt operation
// can have the same shape. Check the referenced Account.Type values to tell
// whether either side is a debt account.
func (tx *Transaction) IsTransfer() bool {
	return tx.hasAccounts() && tx.IncomeAccount != *tx.OutcomeAccount &&
		positiveAmount(tx.Income) && positiveAmount(tx.Outcome)
}

func (tx *Transaction) hasAccounts() bool {
	return tx != nil && !tx.Deleted && strings.TrimSpace(tx.IncomeAccount) != "" &&
		tx.OutcomeAccount != nil && strings.TrimSpace(*tx.OutcomeAccount) != ""
}

func positiveAmount(amount float64) bool {
	return amount > 0 && !math.IsInf(amount, 1)
}
