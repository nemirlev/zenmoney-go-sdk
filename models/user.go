package models

//
// User entities available for reading, creating, updating, and deleting
//

// Account - user account
type Account struct {
	// Primary ID of the account. UUID.
	ID string `json:"id"`

	// User ID associated with the account. See User.ID
	User int `json:"user"`

	// Instrument ID associated with the account. See Instrument.ID
	Instrument Field[int32] `json:"instrument,omitzero"`

	// Type of the account. For example, ccard - credit card, checking - bank account, loan, deposit, cash, debt.
	Type string `json:"type"`

	// Role ID associated with the account. See User.ID
	Role Field[int32] `json:"role,omitzero"`

	// Indicates if the account is private.
	Private Field[bool] `json:"private,omitzero"`

	// Indicates if the account is a savings account.
	Savings Field[bool] `json:"savings,omitzero"`

	// Title of the account. For example, 'My main Sberbank', 'Alfa-Bank Premium', 'Cash'.
	Title string `json:"title"`

	// Indicates if the account is included in the balance. If true, its balance is included in the overall balance and expenses and income are accounted for in reports.
	InBalance bool `json:"inBalance"`

	// Credit limit if the account type is a credit card or bank account.
	CreditLimit Field[Amount] `json:"creditLimit,omitzero"`

	// Balance of the account at the time of opening. If the account type is a loan, the principal amount is specified.
	StartBalance Field[Amount] `json:"startBalance,omitzero"`

	// Current balance of the account.
	Balance Field[Amount] `json:"balance,omitzero"`

	// Company ID associated with the account. Company.ID
	Company Field[int32] `json:"company,omitzero"`

	// Indicates if the account is archived.
	Archive bool `json:"archive"`

	// If true, the ZenMoney app will adjust the account balance to its value in the SMS when recognizing SMS.
	EnableCorrection bool `json:"enableCorrection"`

	// Type of balance correction. For example, 'request'.
	BalanceCorrectionType Field[string] `json:"balanceCorrectionType,omitzero"`

	// Date of opening the deposit/loan.
	StartDate Field[string] `json:"startDate,omitzero"`

	// For deposits - whether interest capitalization is enabled. For loans - whether the loan is annuity.
	Capitalization Field[bool] `json:"capitalization,omitzero"`

	// Interest rate on the account (in percent).
	Percent Field[float64] `json:"percent,omitzero"`

	// Unix timestamp of the last change.
	Changed int64 `json:"changed"`

	// Array of bank account numbers. Usually, the last 4 digits of the account number and the last 4 digits of the bank cards linked to the account.
	SyncID Field[[]string] `json:"syncID,omitzero"`

	// Indicates if SMS recognition is enabled for the account.
	EnableSMS bool `json:"enableSMS"`

	// Term of the loan/deposit in intervals of endDateOffsetInterval starting from the opening date.
	EndDateOffset Field[int32] `json:"endDateOffset,omitzero"`

	// Interval between payments. For example, 'day', 'week', 'month', 'year'.
	EndDateOffsetInterval Field[string] `json:"endDateOffsetInterval,omitzero"`

	// Number of payoff intervals after which payments are made, starting from the next date startDate + payoffInterval.
	PayoffStep Field[int32] `json:"payoffStep,omitzero"`

	// Interval for payments. For example, 'month', 'year'.
	PayoffInterval Field[string] `json:"payoffInterval,omitzero"`
}

// Tag - operation category
type Tag struct {
	// Primary ID of the tag.
	ID string `json:"id"` // UUID

	// User ID associated with the tag.
	User int `json:"user"` // User.id

	// Unix timestamp of the last change.
	Changed int64 `json:"changed"` // Unix timestamp

	// ID of the tag icon.
	Icon Field[string] `json:"icon,omitzero"` // Id иконки категории

	// Indicates if the tag is included in the income budget calculation.
	BudgetIncome bool `json:"budgetIncome"` // Включена ли категория в расчёт дохода в бюджете

	// Indicates if the tag is included in the outcome budget calculation.
	BudgetOutcome bool `json:"budgetOutcome"` // Включена ли категория в расчёт расхода в бюджете

	// Indicates if the expenses for this tag are mandatory. If null, they are also considered mandatory.
	Required Field[bool] `json:"required,omitzero"` // Являются ли расходы по данной категории обязательными

	// Indicates if the tag is archived.
	Archive Field[bool] `json:"archive,omitzero"`

	// Color of the tag icon as a number. Calculated by alpha, red, green, blue (0 <= 255).
	Color Field[int64] `json:"color,omitzero"` // Цвет иконки категории

	// URL of the picture for the tag.
	Picture Field[string] `json:"picture,omitzero"` // Ссылка на картинку для данной категории

	// Title of the tag.
	Title string `json:"title"`

	// Indicates if the tag is for income.
	ShowIncome bool `json:"showIncome"` // Является ли категория доходной

	// Indicates if the tag is for outcome.
	ShowOutcome bool `json:"showOutcome"` // Является ли категория расходной

	// ID of the parent tag. The parent category. Nested level should not exceed 1.
	Parent Field[string] `json:"parent,omitzero"` // Tag.id

	// Static ID of the tag. Only system categories carry one; a user-created
	// category must send an explicit Null[string]().
	StaticID Field[string] `json:"staticId,omitzero"` // Статический ID категории
}

// Budget - user budget
// You can delete the budget for the current month by removing the lock and setting the corresponding amount to 0.
type Budget struct {
	// User ID associated with the budget.
	User int `json:"user"` // User.id

	// Unix timestamp of the last change.
	Changed int64 `json:"changed"` // Unix timestamp

	// Start date of the budget month.
	Date string `json:"date"` // 'yyyy-MM-dd'

	// Tag ID associated with the budget.
	Tag Field[string] `json:"tag,omitzero"` // Tag.id

	// Income budget amount.
	Income Amount `json:"income"` // Доходный бюджет

	// Outcome budget amount.
	Outcome Amount `json:"outcome"` // Расходный бюджет

	// Indicates if the income budget is locked.
	IncomeLock bool `json:"incomeLock"` // Блокировка доходного бюджета

	// Indicates if the outcome budget is locked.
	OutcomeLock bool `json:"outcomeLock"` // Блокировка расходного бюджета

	// Indicates if the income forecast is enabled.
	IsIncomeForecast Field[bool] `json:"isIncomeForecast,omitzero"` // Включен ли прогноз доходов

	// Indicates if the outcome forecast is enabled.
	IsOutcomeForecast Field[bool] `json:"isOutcomeForecast,omitzero"` // Включен ли прогноз расходов
}

// Merchant - operation counterparty (seller, supplier, payer)
type Merchant struct {
	// Primary ID of the merchant.
	ID string `json:"id"` // UUID

	// User ID associated with the merchant.
	User int `json:"user"` // User.id

	// Title of the merchant.
	Title string `json:"title"`

	// Unix timestamp of the last change.
	Changed int64 `json:"changed"` // Unix timestamp

	// Merchant category code. Null when it is not known.
	MCC Field[int] `json:"mcc,omitzero"`
}

// Reminder - a reminder for a financial operation
// Example:
// A Reminder with parameters interval: 'day', step: 7, points: [0, 2, 4], startDate: '2017-03-08', endDate: null
// means that operations need to be repeated every week starting from 2017-03-08 on Wednesdays, Fridays, and Sundays.
// Because 2017-03-08 is a Wednesday, point 0 is Wednesday, point 2 is Friday, and point 4 is Sunday.
// Every week - because the step is 7 days.
type Reminder struct {
	// Primary ID of the reminder. UUID.
	ID string `json:"id"`

	// User.ID associated with the reminder.
	User int `json:"user"`

	// Income amount for the reminder.
	Income Amount `json:"income"`

	// Outcome amount for the reminder.
	Outcome Amount `json:"outcome"`

	// Unix timestamp of the last change.
	Changed int64 `json:"changed"`

	// Instrument.ID for the income.
	IncomeInstrument int `json:"incomeInstrument"`

	// Instrument.ID for the outcome.
	OutcomeInstrument int `json:"outcomeInstrument"`

	// Step interval for the reminder.
	Step Field[int] `json:"step,omitzero"`

	// Points in time for the reminder.
	Points Field[[]int] `json:"points,omitzero"`

	// Tags associated with the reminder. Array of Tag.ID.
	Tag Field[[]string] `json:"tag,omitzero"`

	// Start date of the reminder. Format 'yyyy-MM-dd'.
	StartDate string `json:"startDate"`

	// End date of the reminder. Format 'yyyy-MM-dd'.
	EndDate Field[string] `json:"endDate,omitzero"`

	// Indicates if notifications are enabled for the reminder.
	Notify bool `json:"notify"`

	// Interval for the reminder.
	Interval Field[string] `json:"interval,omitzero"`

	// Account.ID for the income.
	IncomeAccount string `json:"incomeAccount"`

	// Account.ID for the outcome.
	OutcomeAccount string `json:"outcomeAccount"`

	// Comment for the reminder.
	Comment Field[string] `json:"comment,omitzero"`

	// Payee.ID associated with the reminder.
	Payee Field[string] `json:"payee,omitzero"`

	// Merchant.ID associated with the reminder.
	Merchant Field[string] `json:"merchant,omitzero"`
}

// ReminderMarker - a marker for a reminder
type ReminderMarker struct {
	// Primary ID of the reminder marker. UUID.
	ID string `json:"id"`

	// User ID associated with the reminder marker. See User.ID
	User int `json:"user"`

	// Date of the reminder marker. In format 'yyyy-MM-dd'.
	Date string `json:"date"`

	// Income amount for the reminder marker.
	Income Amount `json:"income"`

	// Outcome amount for the reminder marker.
	Outcome Amount `json:"outcome"`

	// Unix timestamp of the last change. In Unix timestamp format.
	Changed int64 `json:"changed"`

	// Instrument.ID for the income.
	IncomeInstrument int `json:"incomeInstrument"`

	// Instrument.ID for the outcome.
	OutcomeInstrument int `json:"outcomeInstrument"`

	// State of the reminder marker.
	State string `json:"state"`

	// Indicates if the reminder marker is a forecast.
	IsForecast Field[bool] `json:"isForecast,omitzero"`

	// Reminder.ID associated with the reminder marker.
	Reminder string `json:"reminder"`

	// Account.ID for the income.
	IncomeAccount string `json:"incomeAccount"`

	// Account.ID for the outcome.
	OutcomeAccount string `json:"outcomeAccount"`

	// Comment for the reminder marker.
	Comment Field[string] `json:"comment,omitzero"`

	// Payee associated with the reminder marker.
	Payee Field[string] `json:"payee,omitzero"`

	// Merchant associated with the reminder marker.
	Merchant Field[string] `json:"merchant,omitzero"`

	// Indicates if notifications are enabled for the reminder marker.
	Notify bool `json:"notify"`

	// Tag.ID associated with the reminder marker.
	Tag Field[[]string] `json:"tag,omitzero"`
}

// Transaction - a financial transaction
//
//	income: incomeAccount=outcomeAccount && income > 0
//	outcome: incomeAccount=outcomeAccount && outcome > 0
//	debt income: type(incomeAccount) == "debt"
//	debt outcome: type(outcomeAccount) == "debt"
//	transfer: other
//
// Examples: https://github.com/zenmoney/ZenPlugins/wiki/ZenMoney-API#transaction
type Transaction struct {
	// Primary ID of the transaction. UUID.
	ID string `json:"id"`

	// User.ID associated with the transaction.
	User int `json:"user"`

	// Date of the transaction. Format 'yyyy-MM-dd'.
	Date string `json:"date"`

	// Income amount for the transaction.
	Income Amount `json:"income"`

	// Outcome amount for the transaction.
	Outcome Amount `json:"outcome"`

	// Unix timestamp of the last change.
	Changed int64 `json:"changed"`

	// Instrument.ID for the income.
	IncomeInstrument int `json:"incomeInstrument"`

	// Instrument.ID for the outcome.
	OutcomeInstrument int `json:"outcomeInstrument"`

	// Unix timestamp of the creation of the transaction.
	Created int64 `json:"created"` // Unix timestamp

	// Original payee of the transaction.
	OriginalPayee Field[string] `json:"originalPayee,omitzero"`

	// Indicates if the transaction is deleted.
	Deleted bool `json:"deleted"`

	// Indicates if the transaction is viewed.
	Viewed Field[bool] `json:"viewed,omitzero"`

	// Indicates if the transaction is on hold.
	Hold Field[bool] `json:"hold,omitzero"`

	// QR code associated with the transaction.
	QRCode Field[string] `json:"qrCode,omitzero"`

	// Source of the transaction.
	Source Field[string] `json:"source,omitzero"`

	// Account.ID for the income.
	IncomeAccount string `json:"incomeAccount"`

	// Account.ID for the outcome.
	OutcomeAccount Field[string] `json:"outcomeAccount,omitzero"`

	// Tags associated with the transaction. Array of Tag.ID.
	Tag Field[[]string] `json:"tag,omitzero"`

	// Comment for the transaction.
	Comment Field[string] `json:"comment,omitzero"`

	// Payee of the transaction.
	Payee Field[string] `json:"payee,omitzero"`

	// Operational income amount.
	OpIncome Field[Amount] `json:"opIncome,omitzero"`

	// Operational outcome amount.
	OpOutcome Field[Amount] `json:"opOutcome,omitzero"`

	// Instrument.ID for the operational income.
	OpIncomeInstrument Field[int] `json:"opIncomeInstrument,omitzero"`

	// Instrument.ID for the operational outcome.
	OpOutcomeInstrument Field[int] `json:"opOutcomeInstrument,omitzero"`

	// Latitude of the transaction location.
	Latitude Field[float64] `json:"latitude,omitzero"` // Широта

	// Longitude of the transaction location.
	Longitude Field[float64] `json:"longitude,omitzero"` // Долгота

	// Merchant.ID associated with the transaction.
	Merchant Field[string] `json:"merchant,omitzero"`

	// Bank ID for the income.
	IncomeBankID Field[string] `json:"incomeBankID,omitzero"`

	// Bank ID for the outcome.
	OutcomeBankID Field[string] `json:"outcomeBankID,omitzero"`

	// Optional category code supplied on the transaction itself.
	MCC Field[int] `json:"mcc,omitzero"`

	// Reminder marker associated with the transaction.
	ReminderMarker Field[string] `json:"reminderMarker,omitzero"`
}
