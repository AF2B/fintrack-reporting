// Package typeset turns a template and its data into a PDF with Typst.
package typeset

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"
)

const (
	compileTimeout = 20 * time.Second
	// slotTimeout leaves time for the document itself before the gateway gives up,
	// after 45 seconds.
	slotTimeout = 10 * time.Second
	// stopDelay is how long a cancelled Typst has to let go of its output.
	stopDelay = time.Second
	// maxProblemBytes keeps the start of what Typst complains about: the rest
	// could repeat the data of a person.
	maxProblemBytes = 300
	// dataName is how a template reads its data.
	dataName = "data"
)

// families are the fonts of the design system. Without one of them Typst would
// replace it in silence.
var families = [...]string{"Inter", "JetBrains Mono", "Playfair Display"}

// Errors reported by this package.
var (
	ErrMissingFont = errors.New("missing font")
	ErrBusy        = errors.New("too many documents at once")
	errCompile     = errors.New("typst failed")
)

// Compiler runs Typst; build it with [New].
type Compiler struct {
	binary string
	fonts  string
	slots  chan struct{}
}

// New builds a compiler after checking that Typst runs and finds every font.
//
// Parameters:
//   - binary: path of the Typst executable
//   - fonts: directory with the fonts of the design system
func New(ctx context.Context, binary, fonts string) (*Compiler, error) {
	compiler := &Compiler{
		binary: binary,
		fonts:  fonts,
		slots:  make(chan struct{}, runtime.GOMAXPROCS(0)), // one core per document
	}
	listed, err := compiler.run(ctx, nil, "fonts")
	if err != nil {
		return nil, err
	}
	found := strings.Split(string(listed), "\n")
	for _, family := range families {
		isListed := slices.ContainsFunc(found, func(line string) bool { return strings.TrimSpace(line) == family })
		if !isListed {
			return nil, fmt.Errorf("%w: %s in %s", ErrMissingFont, family, fonts)
		}
	}
	return compiler, nil
}

// PDF compiles a template. The template reads the data from a variable named
// "data"; nothing touches the disk.
//
// Parameters:
//   - template: Typst source
//   - data: value that JSON can write
//
// The error is [ErrBusy] when no slot is free in time.
func (c *Compiler) PDF(ctx context.Context, template string, data any) ([]byte, error) {
	content, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("write document data: %w", err)
	}
	if err := c.takeSlot(ctx); err != nil {
		return nil, err
	}
	defer func() { <-c.slots }()
	source := io.MultiReader(
		strings.NewReader("#let "+dataName+" = json(bytes("+quote(string(content))+"))\n"),
		strings.NewReader(template),
	)
	return c.run(ctx, source, "compile", "--format", "pdf", "-", "-")
}

func (c *Compiler) takeSlot(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, slotTimeout)
	defer cancel()
	select {
	case c.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("%w: %w", ErrBusy, ctx.Err())
	}
}

func (c *Compiler) run(
	ctx context.Context,
	input io.Reader,
	command string,
	arguments ...string,
) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, compileTimeout)
	defer cancel()

	arguments = slices.Concat(
		[]string{command, "--font-path", c.fonts, "--ignore-system-fonts", "--ignore-embedded-fonts"},
		arguments,
	)
	process := exec.CommandContext(ctx, c.binary, arguments...) //nolint:gosec // both come from the configuration
	process.Env = []string{}                                    // it needs no setting, and must not see ours
	process.Stdin = input
	process.WaitDelay = stopDelay
	var output, problem bytes.Buffer
	process.Stdout, process.Stderr = &output, &problem
	if err := process.Run(); err != nil {
		return nil, fmt.Errorf("%w: %w: %.*s", errCompile, err, maxProblemBytes, problem.String())
	}
	return output.Bytes(), nil
}

// quote writes a Typst text. JSON has no raw line break, so only these two
// letters have a meaning.
func quote(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text) + `"`
}
