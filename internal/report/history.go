package report

import (
	"github.com/AF2B/fintrack-domain/calendar"
	"github.com/AF2B/fintrack-domain/money"
)

// History is everything a person archived, as the ledger compares it.
type History struct {
	Months   []ArchivedMonth `json:"months"`
	Summary  Summary         `json:"summary"`
	Spending []Spent         `json:"spending"`
	Count    int             `json:"count"`
}

// ArchivedMonth is a month of the history, the oldest first.
type ArchivedMonth struct {
	Month       calendar.Month `json:"month"`
	Summary     Summary        `json:"summary"`
	Accumulated money.Cents    `json:"accumulated_cents"`
}

// MonthLine is a line of the comparison between months.
type MonthLine struct {
	Month       string `json:"month"`
	Income      string `json:"income"`
	Expense     string `json:"expense"`
	Balance     string `json:"balance"`
	Accumulated string `json:"accumulated"`
}

// OfHistory writes the report of everything that was archived.
//
// Parameters:
//   - history: what the ledger compares
//   - transactions: every archived entry
//   - labels: name of each category
//   - today: date the report carries
func OfHistory(
	history *History,
	transactions []Transaction,
	labels Labels,
	today calendar.Date,
) *Document {
	months := make([]MonthLine, len(history.Months))
	for index := range history.Months {
		archived := &history.Months[index]
		months[index] = MonthLine{
			Month:       monthName(archived.Month),
			Income:      archived.Summary.Income.String(),
			Expense:     archived.Summary.Expense.String(),
			Balance:     archived.Summary.Balance.String(),
			Accumulated: archived.Accumulated.String(),
		}
	}
	return &Document{
		Title:       "Relatório do histórico",
		Subtitle:    "Meses fechados e arquivos importados · " + countLabel(history.Count),
		GeneratedOn: dateLabel(today),
		Figures:     figures(&history.Summary),
		Flow:        flowBars(&history.Summary),
		Categories:  categoryBars(history.Spending, labels),
		Expenses:    largestExpenses(transactions, labels),
		Months:      months,
	}
}
