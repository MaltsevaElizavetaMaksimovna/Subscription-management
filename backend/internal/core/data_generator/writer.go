package datagenerator

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

const (
	TransactionsFile = "transactions.json"
	CardsFile        = "cards.json"
	GroundTruthFile  = "ground_truth.json"
)

// transactionRecord — формат строки в transactions.json (без признаков сценария).
type transactionRecord struct {
	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"user_id"`
	CardID          uuid.UUID `json:"card_id"`
	MerchantName    string    `json:"merchant_name"`
	Amount          string    `json:"amount"`
	Currency        string    `json:"currency"`
	TransactionType string    `json:"transaction_type"`
	Status          string    `json:"status"`
	TransactionDate string    `json:"transaction_date"`
	Category        *string   `json:"category,omitempty"`
	IsSynthetic     bool      `json:"is_synthetic"`
}

// WriteFiles сохраняет transactions.json и ground_truth.json в каталог dir.
func WriteFiles(dir string, ds *Dataset) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := writeTransactions(filepath.Join(dir, TransactionsFile), ds); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dir, CardsFile), ds.Cards, true); err != nil {
		return err
	}
	return writeJSON(filepath.Join(dir, GroundTruthFile), ds.GroundTruth, true)
}

func writeTransactions(path string, ds *Dataset) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	w := bufio.NewWriter(f)
	if _, err = w.WriteString("[\n"); err != nil {
		return err
	}
	for i, t := range ds.Transactions {
		b, merr := json.Marshal(transactionRecord{
			ID: t.ID, UserID: t.UserID, CardID: t.CardID, MerchantName: t.MerchantName, Amount: money(t.Amount),
			Currency: t.Currency, TransactionType: string(t.Type), Status: string(t.Status),
			TransactionDate: fmtDate(t.TransactionDate), Category: t.Category, IsSynthetic: t.IsSynthetic,
		})
		if merr != nil {
			return merr
		}
		sep := ",\n"
		if i == len(ds.Transactions)-1 {
			sep = "\n"
		}
		if _, err = w.Write(append([]byte("  "), append(b, sep...)...)); err != nil {
			return err
		}
	}
	if _, err = w.WriteString("]\n"); err != nil {
		return err
	}
	return w.Flush()
}

func writeJSON(path string, v any, indent bool) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	enc := json.NewEncoder(f)
	if indent {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(v)
}

// LoadGroundTruth читает ground_truth.json (путь к файлу).
func LoadGroundTruth(path string) (*GroundTruth, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var gt GroundTruth
	if err := json.Unmarshal(b, &gt); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &gt, nil
}
