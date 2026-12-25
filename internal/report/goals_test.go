package report_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/AF2B/fintrack-reporting/internal/report"
)

func goals(t *testing.T) []report.Goal {
	t.Helper()
	deadline := month(t, "2026-12")
	kinds := []report.GoalKind{report.Reserve, report.Purchase, report.Debt, report.Investment, report.Reserve}
	statuses := []report.GoalStatus{
		report.Completed, report.Overdue, report.AtRisk, report.NeedsAttention, report.InProgress,
	}
	list := make([]report.Goal, len(statuses))
	for index, status := range statuses {
		list[index] = report.Goal{
			Name: "Meta", Kind: kinds[index], Target: 1_000_000, Saved: 250_000,
			Deadline: &deadline, Progress: 2_500, Status: status,
		}
	}
	list[0].Deadline = nil
	return list
}

func TestGoalLines(t *testing.T) {
	document, err := report.OfMonth(month(t, "2026-04"), &report.Month{}, goals(t), labels(), day(t, "2026-04-15"))

	require.NoError(t, err)
	require.Len(t, document.Goals, 5)
	require.Equal(t, "—", document.Goals[0].Deadline)
	require.Equal(t, report.Good, document.Goals[0].Tone)
	require.Equal(t, report.GoalLine{
		Name: "Meta", Kind: "Compra", Deadline: "12/2026", Saved: "R$ 2.500,00", Target: "R$ 10.000,00",
		Progress: "25,0%", Status: "Atrasada", Tone: report.Bad,
	}, document.Goals[1])
	require.Equal(t, report.Neutral, document.Goals[4].Tone)
	compile(t, document)
}

func TestGoalWithAnUnknownCode(t *testing.T) {
	for _, change := range []func(*report.Goal){
		func(goal *report.Goal) { goal.Kind = "viagem" },
		func(goal *report.Goal) { goal.Status = "paused" },
	} {
		list := goals(t)
		change(&list[2])
		_, err := report.OfMonth(month(t, "2026-04"), &report.Month{}, list, labels(), day(t, "2026-04-15"))
		require.ErrorIs(t, err, report.ErrUnknownCode)
	}
}
