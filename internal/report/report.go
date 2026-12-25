// Package report decides what a report says. It does no input or output.
package report

import (
	"cmp"
	_ "embed" // brings the template in
	"fmt"
	"slices"

	"github.com/AF2B/fintrack-domain/calendar"
	"github.com/AF2B/fintrack-domain/category"
	"github.com/AF2B/fintrack-domain/flow"
	"github.com/AF2B/fintrack-domain/money"
)

const (
	topCategories = 5
	topExpenses   = 10

	incomeLabel  = "Entradas"
	expenseLabel = "Saídas"
	noValue      = "—"
	noLabel      = "Categoria removida"
)

// Template is the Typst source that draws a [Document].
//
//go:embed report.typ
var Template string

// Labels gives the name of each category.
type Labels map[category.ID]string

// Summary is the total of a period, as the ledger computed it.
type Summary struct {
	Income       money.Cents       `json:"income_cents"`
	Expense      money.Cents       `json:"expense_cents"`
	Balance      money.Cents       `json:"balance_cents"`
	SpendingRate money.BasisPoints `json:"spending_rate_bp"`
}

// Spent is what went to a category, the largest first.
type Spent struct {
	Category category.ID       `json:"category"`
	Total    money.Cents       `json:"total_cents"`
	Share    money.BasisPoints `json:"share_bp"`
}

// Transaction is an entry of the ledger.
type Transaction struct {
	Description string         `json:"description"`
	Category    category.ID    `json:"category"`
	Direction   flow.Direction `json:"direction"`
	Amount      money.Cents    `json:"amount_cents"`
	Date        calendar.Date  `json:"date"`
}

// Month is a month of the ledger.
type Month struct {
	Closed       bool          `json:"closed"`
	Transactions []Transaction `json:"transactions"`
	Summary      Summary       `json:"summary"`
	Spending     []Spent       `json:"spending"`
}

// Document is everything the template draws, already written for a person.
type Document struct {
	Title       string    `json:"title"`
	Subtitle    string    `json:"subtitle"`
	GeneratedOn string    `json:"generated_on"`
	Figures     []Figure  `json:"figures"`
	Flow        []Bar     `json:"flow"`
	Categories  []Bar     `json:"categories"`
	Expenses    []Expense `json:"expenses"`
	// Months and Goals are nil in a report that does not have the section.
	Months []MonthLine `json:"months"`
	Goals  []GoalLine  `json:"goals"`
}

// Figure is a number that opens the report.
type Figure struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Bar is a line of a bar chart.
type Bar struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Share string `json:"share"` // empty when a share means nothing
	// Length is the part of the longest bar: 10,000 fills the line.
	Length money.BasisPoints `json:"length"`
}

// Expense is a line of the largest expenses.
type Expense struct {
	Date        string `json:"date"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Amount      string `json:"amount"`
}

// OfMonth writes the report of a month.
//
// Parameters:
//   - month: which month it is
//   - view: what the ledger keeps about it
//   - goals: every goal, as it is today
//   - labels: name of each category
//   - today: date the report carries
//
// The error is [ErrUnknownCode] when a goal has a kind or a status it cannot name.
func OfMonth(
	month calendar.Month,
	view *Month,
	goals []Goal,
	labels Labels,
	today calendar.Date,
) (*Document, error) {
	lines, err := goalLines(goals)
	if err != nil {
		return nil, err
	}
	subtitle := "Mês aberto"
	if view.Closed {
		subtitle = "Mês fechado"
	}
	return &Document{
		Title:       "Relatório de " + monthName(month),
		Subtitle:    subtitle + " · " + countLabel(len(view.Transactions)),
		GeneratedOn: dateLabel(today),
		Figures:     figures(&view.Summary),
		Flow:        flowBars(&view.Summary),
		Categories:  categoryBars(view.Spending, labels),
		Expenses:    largestExpenses(view.Transactions, labels),
		Goals:       lines,
	}, nil
}

func figures(summary *Summary) []Figure {
	return []Figure{
		{Label: incomeLabel, Value: summary.Income.String()},
		{Label: expenseLabel, Value: summary.Expense.String()},
		{Label: "Saldo", Value: summary.Balance.String()},
		{Label: "Renda gasta", Value: rateLabel(summary)},
	}
}

// rateLabel has no number without an income: there is nothing to compare with.
func rateLabel(summary *Summary) string {
	if summary.Income == 0 {
		return noValue
	}
	return shareLabel(summary.SpendingRate)
}

func flowBars(summary *Summary) []Bar {
	longest := max(summary.Income, summary.Expense)
	if longest == 0 {
		return []Bar{}
	}
	return []Bar{
		{Label: incomeLabel, Value: summary.Income.String(), Length: money.Share(summary.Income, longest)},
		{Label: expenseLabel, Value: summary.Expense.String(), Length: money.Share(summary.Expense, longest)},
	}
}

func categoryBars(spending []Spent, labels Labels) []Bar {
	largest := slices.Clone(spending)
	slices.SortStableFunc(largest, func(a, b Spent) int { return cmp.Compare(b.Total, a.Total) })
	largest = largest[:min(topCategories, len(largest))]

	bars := make([]Bar, len(largest))
	for index, spent := range largest {
		bars[index] = Bar{
			Label:  labels.of(spent.Category),
			Value:  spent.Total.String(),
			Share:  shareLabel(spent.Share),
			Length: money.Share(spent.Total, largest[0].Total),
		}
	}
	return bars
}

// largestExpenses keeps the order of the ledger between equal amounts.
func largestExpenses(transactions []Transaction, labels Labels) []Expense {
	expenses := make([]*Transaction, 0, len(transactions))
	for index := range transactions {
		if transactions[index].Direction == flow.Expense {
			expenses = append(expenses, &transactions[index])
		}
	}
	slices.SortStableFunc(expenses, func(a, b *Transaction) int { return cmp.Compare(b.Amount, a.Amount) })
	expenses = expenses[:min(topExpenses, len(expenses))]

	lines := make([]Expense, len(expenses))
	for index, expense := range expenses {
		lines[index] = Expense{
			Date:        dateLabel(expense.Date),
			Description: expense.Description,
			Category:    labels.of(expense.Category),
			Amount:      expense.Amount.String(),
		}
	}
	return lines
}

func (l Labels) of(id category.ID) string {
	if label, known := l[id]; known {
		return label
	}
	return noLabel
}

func countLabel(count int) string {
	if count == 1 {
		return "1 lançamento"
	}
	return fmt.Sprintf("%d lançamentos", count)
}

// shareLabel writes a proportion with one decimal, such as "12,3%".
func shareLabel(share money.BasisPoints) string {
	const (
		tenth = 10 // basis points in a tenth of a percent
		whole = 10 // tenths in a percent
	)
	tenths := (share + tenth/2) / tenth
	return fmt.Sprintf("%d,%d%%", tenths/whole, tenths%whole)
}

func dateLabel(date calendar.Date) string {
	return date.Time().Format("02/01/2006")
}

// monthNames follow the calendar.
var monthNames = [...]string{
	"janeiro", "fevereiro", "março", "abril", "maio", "junho",
	"julho", "agosto", "setembro", "outubro", "novembro", "dezembro",
}

func monthName(month calendar.Month) string {
	return fmt.Sprintf("%s de %d", monthNames[month.Month()-1], month.Year())
}
