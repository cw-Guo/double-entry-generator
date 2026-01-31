package bofa

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func sanitizeColumn(column string) string {
	return strings.Trim(strings.TrimSpace(column), "\t")
}

func parseAmount(s string) (float64, error) {
	// Remove commas from numbers like "6,450.49"
	s = strings.ReplaceAll(s, ",", "")
	return strconv.ParseFloat(s, 64)
}

// parseLineToTransaction parses a line in the csv file to a Transaction.
// Date,Description,Amount,Running Balance
func (bofa *Bofa) parseLineToTransaction(Columns []string) error {
	// sanitize the lines in the csv file
	for idx, col := range Columns {
		Columns[idx] = sanitizeColumn(col)
	}

	var transaction Transaction
	var err error
	transaction.Date, err = time.Parse(LocalTimeFormat, Columns[0])
	if err != nil {
		return fmt.Errorf("failed to parse date %s: %v", Columns[0], err)
	}
	transaction.Description = Columns[1]
	if Columns[2] == "" {
		transaction.Amount = 0 // Only for the balance record
	} else {
		transaction.Amount, err = parseAmount(Columns[2])
		if err != nil {
			return fmt.Errorf("failed to parse amount %s: %v", Columns[2], err)
		}
	}

	transaction.Balance, err = parseAmount(Columns[3])
	if err != nil {
		return fmt.Errorf("failed to parse balance %s: %v", Columns[3], err)
	}

	bofa.Transactions = append(bofa.Transactions, transaction)
	return nil
}
