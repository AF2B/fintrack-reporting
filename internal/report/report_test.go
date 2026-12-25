package report_test

import (
	"cmp"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/AF2B/fintrack-domain/calendar"
	"github.com/AF2B/fintrack-domain/category"
	"github.com/AF2B/fintrack-domain/flow"
	"github.com/AF2B/fintrack-domain/money"

	"github.com/AF2B/fintrack-reporting/internal/report"
	"github.com/AF2B/fintrack-reporting/internal/typeset"
)

func TestOfMonth(t *testing.T) {
	document, err := report.OfMonth(month(t, "2026-03"), busyMonth(t), goals(t), labels(), day(t, "2026-04-15"))
	require.NoError(t, err)

	require.Equal(t, "Relatório de março de 2026", document.Title)
	require.Equal(t, "Mês fechado · 13 lançamentos", document.Subtitle)
	require.Equal(t, "15/04/2026", document.GeneratedOn)
	require.Equal(t, []report.Figure{
		{Label: "Entradas", Value: "R$ 1.000,00"},
		{Label: "Saídas", Value: "R$ 1.234,56"},
		{Label: "Saldo", Value: "-R$ 234,56"},
		{Label: "Renda gasta", Value: "123,5%"},
	}, document.Figures)
	require.EqualValues(t, 8100, document.Flow[0].Length)
	require.Equal(t, money.Whole, document.Flow[1].Length)

	require.Len(t, document.Categories, 5, "only the largest categories")
	require.Equal(t, "Moradia", document.Categories[0].Label)
	require.Equal(t, "Categoria removida", document.Categories[1].Label)

	require.Len(t, document.Expenses, 10, "only the largest expenses")
	require.Equal(t, "R$ 0,12", document.Expenses[0].Amount)
	require.Equal(t, "R$ 0,03", document.Expenses[9].Amount)
}

// No font of the design system has emoji: each one would be drawn as an empty box.
func TestEmojiIsLeftOut(t *testing.T) {
	document, err := report.OfMonth(month(t, "2026-03"), busyMonth(t), nil, labels(), day(t, "2026-04-15"))
	require.NoError(t, err)
	compiler := newCompiler(t)
	for written, drawn := range map[string]string{
		"Bolo 🎂":          "Bolo",
		"Bolo 🎂 de festa": "Bolo de festa",
		"Família 👨‍👩‍👧 e ❤️ 👍🏽 🇧🇷": "Família e",
		"Nota 10 # * © ™ 1ª":       "Nota 10 # * © ™ 1ª",
	} {
		t.Run(written, func(t *testing.T) {
			check := fmt.Sprintf(`#context assert.eq(measure("%s").width, measure("%s").width)`, written, drawn) //nolint:gocritic // %q writes escapes that Typst does not read

			_, err := compiler.PDF(t.Context(), report.Template+check, document)

			require.NoError(t, err)
		})
	}
}

func TestMonthWithoutEntries(t *testing.T) {
	document, err := report.OfMonth(month(t, "2026-04"), &report.Month{}, nil, labels(), day(t, "2026-04-15"))
	require.NoError(t, err)

	require.Equal(t, "Mês aberto · 0 lançamentos", document.Subtitle)
	require.Equal(t, "—", document.Figures[3].Value)
	compile(t, document)
}

func TestTemplateDrawsADocument(t *testing.T) {
	document, err := report.OfMonth(month(t, "2026-03"), busyMonth(t), goals(t), labels(), day(t, "2026-04-15"))
	require.NoError(t, err)
	compile(t, document)
}

// A text that does not break would be drawn over the next column.
func TestLongWordBreaks(t *testing.T) {
	document, err := report.OfMonth(month(t, "2026-03"), busyMonth(t), nil, labels(), day(t, "2026-04-15"))
	require.NoError(t, err)
	compiler := newCompiler(t)
	const check = `#context assert(measure(block(width: 60pt, "x" * 200)).height > 10 * measure("x").height)`

	_, err = compiler.PDF(t.Context(), report.Template+check, document)

	require.NoError(t, err)
}

// busyMonth has more of everything than a report shows.
func busyMonth(t *testing.T) *report.Month {
	t.Helper()
	const expenses = 12
	view := &report.Month{
		Closed: true,
		Transactions: []report.Transaction{
			{Description: "Salário", Category: category.Other, Direction: flow.Income, Amount: 100_000, Date: day(t, "2026-03-05")},
		},
		Summary: report.Summary{Income: 100_000, Expense: 123_456, Balance: -23_456, SpendingRate: 12_346},
	}
	for index := range expenses {
		view.Transactions = append(view.Transactions, report.Transaction{
			Description: fmt.Sprintf("Compra #%d com $texto$ *solto*", index),
			Category:    category.Other,
			Direction:   flow.Expense,
			Amount:      money.Cents(index + 1),
			Date:        day(t, "2026-03-10"),
		})
	}
	for index, builtin := range category.Builtins()[:6] {
		view.Spending = append(view.Spending, report.Spent{
			Category: builtin.ID, Total: money.Cents(50_000 / (index + 1)), Share: 1_000,
		})
	}
	return view
}

// labels misses the second category on purpose.
func labels() report.Labels {
	names := make(report.Labels)
	for index, builtin := range category.Builtins() {
		if index != 1 {
			names[builtin.ID] = builtin.Label
		}
	}
	return names
}

// compile draws the document. REPORT_OUTPUT keeps the file, to look at it.
func compile(t *testing.T, document *report.Document) {
	t.Helper()
	content, err := newCompiler(t).PDF(t.Context(), report.Template, document)
	require.NoError(t, err)
	if directory := os.Getenv("REPORT_OUTPUT"); directory != "" {
		require.NoError(t, os.WriteFile(directory+"/"+t.Name()+".pdf", content, 0o600))
	}
}

func newCompiler(t *testing.T) *typeset.Compiler {
	t.Helper()
	compiler, err := typeset.New(t.Context(), cmp.Or(os.Getenv("TYPST_BINARY"), "../../bin/typst"), "../../fonts")
	require.NoError(t, err)
	return compiler
}

func month(t *testing.T, text string) calendar.Month {
	t.Helper()
	parsed, err := calendar.ParseMonth(text)
	require.NoError(t, err)
	return parsed
}

func day(t *testing.T, text string) calendar.Date {
	t.Helper()
	parsed, err := calendar.ParseDate(text)
	require.NoError(t, err)
	return parsed
}
