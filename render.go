package nexuscharcard

import (
	"fmt"
	"os/exec"
	"strings"
)

// RenderFormat controls how the image is rendered in the terminal.
type RenderFormat int

const (
	// Symbols uses Unicode block characters with 24-bit truecolor — fast, no flicker, great in TUI grids.
	Symbols RenderFormat = iota
	// Sixel uses true pixel rendering — photo quality, best for single card detail views.
	Sixel
)

// RenderOptions controls the terminal image output.
type RenderOptions struct {
	Width  int          // character columns
	Height int          // character rows
	Format RenderFormat
}

// DefaultGridOptions returns options suitable for a card grid thumbnail.
func DefaultGridOptions() RenderOptions {
	return RenderOptions{Width: 18, Height: 9, Format: Symbols}
}

// DefaultDetailOptions returns options suitable for a full card portrait.
func DefaultDetailOptions() RenderOptions {
	return RenderOptions{Width: 40, Height: 22, Format: Sixel}
}

// RenderPortrait renders a PNG image to terminal output using chafa.
// Returns the ANSI/sixel string to be printed directly.
func RenderPortrait(imagePath string, opts RenderOptions) (string, error) {
	if _, err := exec.LookPath("chafa"); err != nil {
		return "", fmt.Errorf("chafa not found — install with: apk add chafa")
	}

	format := "symbols"
	if opts.Format == Sixel {
		format = "sixel"
	}

	size := fmt.Sprintf("%dx%d", opts.Width, opts.Height)
	cmd := exec.Command("chafa",
		"--format", format,
		"--size", size,
		"--stretch",
		imagePath,
	)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("chafa render failed: %w", err)
	}
	return string(out), nil
}

// RenderPortraitCard renders the portrait of a loaded Card.
func RenderPortraitCard(card *Card, opts RenderOptions) (string, error) {
	if card.SourcePath == "" {
		return "", fmt.Errorf("card has no source path")
	}
	return RenderPortrait(card.SourcePath, opts)
}

// CardSummary returns a compact one-line summary of a card for list views.
func CardSummary(card *Card, width int) string {
	if card.Data == nil {
		return ""
	}
	name := card.Data.Name
	tags := strings.Join(card.Data.Tags, " ")
	desc := card.Data.Description
	if len(desc) > 60 {
		desc = desc[:57] + "..."
	}
	desc = strings.ReplaceAll(desc, "\n", " ")
	summary := fmt.Sprintf("%-20s  %-40s  %s", name, desc, tags)
	if width > 0 && len(summary) > width {
		summary = summary[:width]
	}
	return summary
}
