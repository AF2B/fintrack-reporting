package report

import (
	"errors"
	"fmt"

	"github.com/AF2B/fintrack-domain/calendar"
	"github.com/AF2B/fintrack-domain/money"
)

// ErrUnknownCode reports a code of the goals service that has no label.
var ErrUnknownCode = errors.New("unknown code")

// GoalKind is what a goal is for, as the goals service writes it.
type GoalKind string

// Every kind of goal.
const (
	Reserve    GoalKind = "reserva"
	Purchase   GoalKind = "compra"
	Debt       GoalKind = "divida"
	Investment GoalKind = "investimento"
)

// Label returns the kind as a person reads it. The error is [ErrUnknownCode].
func (k GoalKind) Label() (string, error) {
	switch k {
	case Reserve:
		return "Reserva", nil
	case Purchase:
		return "Compra", nil
	case Debt:
		return "Quitar dívida", nil
	case Investment:
		return "Investimento", nil
	}
	return "", fmt.Errorf("%w: goal kind %q", ErrUnknownCode, string(k))
}

// GoalStatus tells how a goal is going, as the goals service writes it.
type GoalStatus string

// Every status of a goal.
const (
	Completed      GoalStatus = "completed"
	Overdue        GoalStatus = "overdue"
	AtRisk         GoalStatus = "at_risk"
	NeedsAttention GoalStatus = "attention"
	InProgress     GoalStatus = "in_progress"
)

// Label returns the status as a person reads it. The error is [ErrUnknownCode].
func (s GoalStatus) Label() (string, error) {
	switch s {
	case Completed:
		return "Concluída", nil
	case Overdue:
		return "Atrasada", nil
	case AtRisk:
		return "Em risco", nil
	case NeedsAttention:
		return "Atenção", nil
	case InProgress:
		return "Em andamento", nil
	}
	return "", fmt.Errorf("%w: goal status %q", ErrUnknownCode, string(s))
}

// tone is the color of a status: only a late goal is an error.
func (s GoalStatus) tone() Tone {
	switch s {
	case Completed:
		return Good
	case Overdue:
		return Bad
	case AtRisk, NeedsAttention, InProgress:
		return Neutral
	}
	return Neutral
}

// Tone is the color of a text, as the template knows it.
type Tone string

// Every tone.
const (
	Neutral Tone = "neutral"
	Good    Tone = "good"
	Bad     Tone = "bad"
)

// Goal is a goal as the goals service sees it today.
type Goal struct {
	Name     string            `json:"name"`
	Kind     GoalKind          `json:"kind"`
	Target   money.Cents       `json:"target_cents"`
	Saved    money.Cents       `json:"saved_cents"`
	Deadline *calendar.Month   `json:"deadline"`
	Progress money.BasisPoints `json:"progress_bp"`
	Status   GoalStatus        `json:"status"`
}

// GoalLine is a line of the goals.
type GoalLine struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Deadline string `json:"deadline"`
	Saved    string `json:"saved"`
	Target   string `json:"target"`
	Progress string `json:"progress"`
	Status   string `json:"status"`
	Tone     Tone   `json:"tone"`
}

// goalLines keeps the order of the goals service.
func goalLines(goals []Goal) ([]GoalLine, error) {
	lines := make([]GoalLine, len(goals))
	for index := range goals {
		goal := &goals[index]
		kind, kindErr := goal.Kind.Label()
		status, statusErr := goal.Status.Label()
		if err := errors.Join(kindErr, statusErr); err != nil {
			return nil, err
		}
		deadline := noValue
		if goal.Deadline != nil {
			deadline = fmt.Sprintf("%02d/%d", goal.Deadline.Month(), goal.Deadline.Year())
		}
		lines[index] = GoalLine{
			Name:     goal.Name,
			Kind:     kind,
			Deadline: deadline,
			Saved:    goal.Saved.String(),
			Target:   goal.Target.String(),
			Progress: shareLabel(goal.Progress),
			Status:   status,
			Tone:     goal.Status.tone(),
		}
	}
	return lines, nil
}
