package bofa

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"

	"github.com/deb-sig/double-entry-generator/v2/pkg/io/reader"
	"github.com/deb-sig/double-entry-generator/v2/pkg/ir"
)

type Bofa struct {
	LineNum      int           `json:"line_num,omitempty"`
	Transactions []Transaction `json:"transactions,omitempty"`
	Mode         CardMode      `json:"mode,omitempty"`
}

func New() *Bofa {
	return &Bofa{
		LineNum:      0,
		Transactions: make([]Transaction, 0),
		Mode:         DebitMode,
	}
}

func (bofa *Bofa) Translate(filename string) (*ir.IR, error) {
	log.SetPrefix("[Provider-Bofa] ")

	billReader, err := reader.GetReader(filename)
	if err != nil {
		return nil, fmt.Errorf("can't get bill reader, err: %v", err)
	}

	csvReader := csv.NewReader(billReader)
	csvReader.LazyQuotes = true
	csvReader.FieldsPerRecord = -1

	for {
		line, err := csvReader.Read()
		if err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}

		bofa.LineNum++

		if bofa.LineNum == 6 {
			if line[0] == "Date" {
				bofa.Mode = DebitMode
				continue
			}
		}
		if bofa.Mode == DebitMode && bofa.LineNum <= 6 {
			// bypass the useless
			continue
		}

		if bofa.Mode == DebitMode {
			err = bofa.parseLineToTransaction(line)
			if err != nil {
				return nil, fmt.Errorf("failed to parse line: %v", err)
			}
		} else {
			// TODO: implement credit mode
		}
		log.Printf("Parsed %d lines of the file %s", bofa.LineNum, filename)
	}
	return bofa.convertToIR(), nil
}
