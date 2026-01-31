package bofa

import "time"

type Statistics struct {
}

type Transaction struct {
	Date        time.Time // Transaction Date
	Description string    // Description
	Amount      float64   // Amount
	Balance     float64   // Balance
}

type CardMode string

const (
	DebitMode  CardMode = "Debit"
	CreditMode CardMode = "Credit"
)

const LocalTimeFormat = "01/02/2006"
