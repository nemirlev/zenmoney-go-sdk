package models

import "strings"

// IsIncome reports whether a live transaction credits a single account.
// Nil, deleted and incomplete account pairs have no classification.
func (tx *Transaction) IsIncome() bool {
	return tx.hasAccounts() && tx.IncomeAccount == tx.OutcomeAccount.value &&
		tx.Income.Sign() > 0 && tx.Outcome.IsZero()
}

// IsExpense reports whether a live transaction debits a single account.
func (tx *Transaction) IsExpense() bool {
	return tx.hasAccounts() && tx.IncomeAccount == tx.OutcomeAccount.value &&
		tx.Income.IsZero() && tx.Outcome.Sign() > 0
}

// IsTransfer reports whether a live transaction moves positive amounts between
// distinct accounts. The amounts can use different instruments. A debt operation
// can have the same shape. Check the referenced Account.Type values to tell
// whether either side is a debt account.
func (tx *Transaction) IsTransfer() bool {
	return tx.hasAccounts() && tx.IncomeAccount != tx.OutcomeAccount.value &&
		tx.Income.Sign() > 0 && tx.Outcome.Sign() > 0
}

func (tx *Transaction) hasAccounts() bool {
	return tx != nil && !tx.Deleted && strings.TrimSpace(tx.IncomeAccount) != "" &&
		tx.OutcomeAccount.valid && strings.TrimSpace(tx.OutcomeAccount.value) != ""
}
