package report_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/AF2B/fintrack-reporting/internal/report"
)

func TestOfHistory(t *testing.T) {
	march := busyMonth(t)
	history := &report.History{
		Months: []report.ArchivedMonth{
			{Month: month(t, "2026-02"), Summary: report.Summary{Income: 50_000, Balance: 50_000}, Accumulated: 50_000},
			{Month: month(t, "2026-03"), Summary: march.Summary, Accumulated: 26_544},
		},
		Summary: march.Summary, Spending: march.Spending, Count: 14,
	}

	document := report.OfHistory(history, march.Transactions, labels(), day(t, "2026-04-15"))

	require.Equal(t, "Meses fechados e arquivos importados · 14 lançamentos", document.Subtitle)
	require.Equal(t, report.MonthLine{
		Month: "março de 2026", Income: "R$ 1.000,00", Expense: "R$ 1.234,56",
		Balance: "-R$ 234,56", Accumulated: "R$ 265,44",
	}, document.Months[1])
	require.Nil(t, document.Goals, "the history says nothing about goals")
	compile(t, document)
}

func TestHistoryWithoutArchives(t *testing.T) {
	compile(t, report.OfHistory(&report.History{}, nil, labels(), day(t, "2026-04-15")))
}
