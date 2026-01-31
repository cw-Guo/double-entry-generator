package bofa

import (
	"math"

	"github.com/deb-sig/double-entry-generator/v2/pkg/ir"
)

func (bofa *Bofa) convertToIR() *ir.IR {
	itermediateRepresentation := ir.New()
	for _, transaction := range bofa.Transactions {
		irO := ir.Order{
			Peer:    "BofA",
			Item:    transaction.Description,
			PayTime: transaction.Date,
			Type:    getTypeFromAmount(transaction.Amount),
			Money:   getMoneyFromAmount(transaction.Amount),
		}
		itermediateRepresentation.Orders = append(itermediateRepresentation.Orders, irO)
	}
	return itermediateRepresentation
}

func getTypeFromAmount(amount float64) ir.Type {
	if amount > 0 {
		return ir.TypeSend
	} else {
		return ir.TypeRecv
	}
}

func getMoneyFromAmount(amount float64) float64 {
	return math.Abs(amount)
}
