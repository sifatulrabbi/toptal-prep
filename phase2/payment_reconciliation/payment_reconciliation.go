package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var invoiceRgx = regexp.MustCompile(`INV-\d+`)

type LedgerItem struct {
	EntryID   string
	Date      time.Time
	Reference string
	Customer  string
	Amount    float64
}

type BankTrx struct {
	TxnID       string
	PostedAt    time.Time
	Description string
	Amount      float64
}

// {
//   "ledger_rows": 0,
//   "bank_rows": 0,
//   "rejected_lines": {"ledger": [0], "bank": [0]},
//   "matched_by_reference": 0,
//   "matched_by_amount": 0,
//   "amount_mismatches": [{"reference": "", "entry_id": "", "txn_id": "", "ledger_cents": 0, "bank_cents": 0, "diff_cents": 0}],
//   "unmatched_ledger": 0,
//   "unmatched_bank": 0,
//   "totals": {"matched_cents": 0, "unmatched_ledger_cents": 0, "unmatched_bank_cents": 0}
// }

type Report struct {
	LedgerRows         int              `json:"ledger_rows"`
	BankRows           int              `json:"bank_rows"`
	RejectedLines      map[string][]int `json:"rejected_lines"`
	MatchedByReference int              `json:"matched_by_reference"`
	MatchedByAmount    int              `json:"matched_by_amount"`
	AmountMismatches   any              `json:"amount_mismatches"`
}

type AmountMismatch struct {
	Reference   string `json:"reference"`
	EntryID     string `json:"entry_id"`
	TxnID       string `json:"txn_id"`
	LedgerCents int    `json:"ledger_cents"`
	BankCents   int    `json:"bank_cents"`
}

func main() {
	ledgers, skippedLedgerLines := parseLedgerCsv("p2-reconciliation/ledger.csv")
	bankTrxs, skippedBankLines := parseBookCsv("p2-reconciliation/bank.csv")

	l, b := prepareHashTable(ledgers, bankTrxs)
	buildReport(l, b, skippedLedgerLines, skippedBankLines)
}

func buildReport(l map[string]LedgerItem, b map[string]BankTrx, skippedLedgerLines, skippedBankLines []int) {
	report := Report{}
}

func prepareHashTable(l []LedgerItem, b []BankTrx) (map[string]LedgerItem, map[string]BankTrx) {
	lt := map[string]LedgerItem{}
	bt := map[string]BankTrx{}

	for _, v := range l {
		lt[v.Reference] = v
	}
	for _, v := range b {
		bt[v.Description] = v
	}
	return lt, bt
}

func parseLedgerCsv(p string) ([]LedgerItem, []int) {
	// For this test assuming the file's header won't change but in a production
	// setting I'll be using a step to verify the header's sequence matches the
	// expected sequence.

	ledgers := []LedgerItem{}
	skippedLines := []int{0}
	idx := 0

	// entry_id,date,reference,customer,amount
	// L-0001,2026-11-18,INV-1001,Meridian Ltd,6811.01
	readCsvFile(p, func(r []string) {
		idx++

		t, err := time.Parse("2006-01-02", r[1])
		if err != nil {
			fmt.Printf("Invalid date: %s | skipping the line\n", r[1])
			skippedLines = append(skippedLines, idx)
			return
		}

		amount, err := strconv.ParseFloat(r[4], 64)
		if err != nil {
			fmt.Printf("Invalid amount: %s | skipping the line\n", r[4])
			skippedLines = append(skippedLines, idx)
			return
		}

		ledger := LedgerItem{r[0], t, r[2], r[3], amount}
		ledgers = append(ledgers, ledger)
	})

	return ledgers, skippedLines
}

func parseBookCsv(p string) ([]BankTrx, []int) {
	skippedLines := []int{0}
	bankTrxs := []BankTrx{}
	idx := 0

	// txn_id,posted_at,description,amount
	// B-90001,13/11/2026,TRANSFER INV-1139 LUMEN CO,"3,180.67"
	readCsvFile(p, func(r []string) {
		idx++

		t, err := time.Parse("02/01/2006", r[1])
		if err != nil {
			fmt.Printf("Invalid date: %q err: %v | skipping the line\n", r[1], err)
			skippedLines = append(skippedLines, idx)
			return
		}

		amount, err := strconv.ParseFloat(
			strings.TrimSpace(strings.ReplaceAll(r[3], ",", "")),
			64,
		)
		if err != nil {
			fmt.Printf("Invalid amount: %q err: %v | skipping the line\n", r[3], err)
			skippedLines = append(skippedLines, idx)
			return
		}

		bankTrxs = append(bankTrxs, BankTrx{r[0], t, invoiceRgx.FindString(r[2]), amount})
	})
	return bankTrxs, skippedLines
}

func readCsvFile(p string, onRead func([]string)) {
	f, err := os.Open(p)
	checkAndFail(err, "Failed to load", p)
	defer func() {
		checkAndFail(f.Close())
	}()

	reader := csv.NewReader(f)
	_, _ = reader.Read() // Reading the header

	for {
		r, err := reader.Read()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			checkAndFail(err, "Failed to fully read the file.")
		}
		onRead(r)
	}
}

func checkAndFail(e error, messages ...string) {
	if e != nil {
		log.Fatalf("%v %v\n", messages, e)
	}
}
