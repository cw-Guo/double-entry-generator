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
	transaction.Amount, err = strconv.ParseFloat(Columns[2], 64)
	if err != nil {
		return fmt.Errorf("failed to parse amount %s: %v", Columns[2], err)
	}
	transaction.Balance, err = strconv.ParseFloat(Columns[3], 64)
	if err != nil {
		return fmt.Errorf("failed to parse balance %s: %v", Columns[3], err)
	}

	bofa.Transactions = append(bofa.Transactions, transaction)
	return nil
}
