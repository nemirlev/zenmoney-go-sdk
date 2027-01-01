package models

import (
	"slices"
	"time"
	"uuid"
)

type transactionOptions struct {
	date  string
	payee Field[string]
	tags  []string
}

// TransactionOption sets optional fields on a new transaction. Options apply
// in order, with the last value for each field taking precedence.
type TransactionOption func(*transactionOptions)

// WithDate sets the operation date (YYYY-MM-DD) without changing the creation
// or modification time. The default is today's date in the local time zone.
func WithDate(date string) TransactionOption {
	return func(o *transactionOptions) { o.date = date }
}

// WithPayee sets the transaction's payee.
func WithPayee(payee string) TransactionOption {
	return func(o *transactionOptions) { o.payee = Value(payee) }
}

// WithTags sets the transaction's category IDs. WithTags() sends an empty
// array. Without this option, a new transaction sends null.
func WithTags(ids ...string) TransactionOption {
	tags := append([]string{}, ids...)
	return func(o *transactionOptions) { o.tags = slices.Clone(tags) }
}

// NewExpense builds a validated expense locally. Both sides reference the same
// account and instrument. The positive amount becomes outcome and income is zero.
// Each call generates a new UUID and sets created and changed to the same Unix
// second. Keep the returned transaction when retrying a write.
func NewExpense(user int, account string, instrument int, amount Amount, opts ...TransactionOption) (Transaction, error) {
	tx := singleAccount(user, account, instrument)
	tx.Outcome = amount
	return newTransaction(tx, opts...)
}

// NewIncome builds a validated income transaction with the same defaults and
// options as NewExpense. The positive amount becomes income and outcome is zero.
func NewIncome(user int, account string, instrument int, amount Amount, opts ...TransactionOption) (Transaction, error) {
	tx := singleAccount(user, account, instrument)
	tx.Income = amount
	return newTransaction(tx, opts...)
}

func singleAccount(user int, account string, instrument int) Transaction {
	return Transaction{
		User:              user,
		IncomeAccount:     account,
		OutcomeAccount:    Value(account),
		IncomeInstrument:  instrument,
		OutcomeInstrument: instrument,
	}
}

// TransferSide describes one account and the positive amount in its instrument.
type TransferSide struct {
	Account    string
	Instrument int
	Amount     Amount
}

// NewTransfer debits source and credits destination using the defaults of
// NewExpense. Supply both amounts explicitly, including for currency exchanges.
// The accounts must be distinct. No exchange rate is inferred.
func NewTransfer(user int, source, destination TransferSide, opts ...TransactionOption) (Transaction, error) {
	if source.Account == destination.Account {
		return Transaction{}, invalidTransaction("outcomeAccount and incomeAccount must differ for a transfer")
	}
	return newTransaction(Transaction{
		User:              user,
		OutcomeAccount:    Value(source.Account),
		OutcomeInstrument: source.Instrument,
		Outcome:           source.Amount,
		IncomeAccount:     destination.Account,
		IncomeInstrument:  destination.Instrument,
		Income:            destination.Amount,
	}, opts...)
}

func newTransaction(tx Transaction, opts ...TransactionOption) (Transaction, error) {
	now := time.Now()
	options := transactionOptions{date: now.Format(time.DateOnly), payee: Null[string]()}
	for _, opt := range opts {
		if opt == nil {
			return Transaction{}, invalidTransaction("nil transaction option")
		}
		opt(&options)
	}
	// Supply explicit nulls for the nullable members of a new diff record.
	tx.Hold = Null[bool]()
	tx.OriginalPayee, tx.Comment, tx.Merchant = Null[string](), Null[string](), Null[string]()
	tx.ReminderMarker, tx.MCC = Null[string](), Null[int]()
	tx.OpIncome, tx.OpOutcome = Null[Amount](), Null[Amount]()
	tx.OpIncomeInstrument, tx.OpOutcomeInstrument = Null[int](), Null[int]()
	tx.Latitude, tx.Longitude = Null[float64](), Null[float64]()
	tx.ID = uuid.NewV4().String()
	tx.Created, tx.Changed = now.Unix(), now.Unix()
	tx.Date, tx.Payee, tx.Tag = options.date, options.payee, Value(options.tags)
	if err := tx.ValidateForWrite(); err != nil {
		return Transaction{}, err
	}
	return tx, nil
}
