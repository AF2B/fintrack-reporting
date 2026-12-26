package typeset_test

import (
	"cmp"
	"context"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/AF2B/fintrack-reporting/internal/typeset"
)

// echo fails to compile unless the data arrives exactly as it was sent.
const echo = `#assert.eq(data.text, data.letters.join(""))
#data.text`

type sample struct {
	Text    string   `json:"text"`
	Letters []string `json:"letters"`
}

func TestPDFKeepsAnyText(t *testing.T) {
	compiler := newCompiler(t)
	for _, text := range []string{
		"Padaria", `"#panic("x")`, `\`, `\"`, "a\nb\tc", "#let data = 1", "ção 🍽️ </script>", "\\u{41}", "$ * _ @x",
	} {
		content, err := compiler.PDF(t.Context(), echo, newSample(text))
		require.NoError(t, err, text)
		require.Equal(t, "%PDF-", string(content[:5]))
	}
}

func TestPDFReportsABrokenTemplate(t *testing.T) {
	_, err := newCompiler(t).PDF(t.Context(), "#unknown", nil)
	require.ErrorContains(t, err, "typst failed")
}

func TestPDFStopsWithTheRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := newCompiler(t).PDF(ctx, echo, newSample("x"))
	require.ErrorIs(t, err, context.Canceled)
}

// The gateway gives up after 45 seconds with an error that explains nothing.
func TestPDFDoesNotWaitForeverForASlot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		compiler := newCompiler(t)
		compiler.Occupy()
		start := time.Now()

		_, err := compiler.PDF(t.Context(), echo, newSample("x"))

		require.ErrorIs(t, err, typeset.ErrBusy)
		require.Less(t, time.Since(start), 15*time.Second)
	})
}

func TestNewRequiresEveryFont(t *testing.T) {
	_, err := typeset.New(t.Context(), binary(), t.TempDir())
	require.ErrorIs(t, err, typeset.ErrMissingFont)

	_, err = typeset.New(t.Context(), "/no/typst", t.TempDir())
	require.Error(t, err)
}

func newSample(text string) sample {
	letters := make([]string, 0, len(text))
	for _, letter := range text {
		letters = append(letters, string(letter))
	}
	return sample{Text: text, Letters: letters}
}

func newCompiler(t *testing.T) *typeset.Compiler {
	t.Helper()
	compiler, err := typeset.New(t.Context(), binary(), "../../fonts")
	require.NoError(t, err)
	return compiler
}

// binary is the Typst that `make test` installs.
func binary() string {
	return cmp.Or(os.Getenv("TYPST_BINARY"), "../../bin/typst")
}
