package nexuscharcard

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// RenderFormat controls how the image is rendered in the terminal.
type RenderFormat int

const (
	// Symbols uses Unicode block characters with 24-bit truecolor.
	// Works in any terminal including tmux. Best for list thumbnails.
	Symbols RenderFormat = iota
	// Sixel uses true pixel rendering at full 24-bit color.
	// Requires a sixel-capable terminal (foot, xterm -ti vt340, etc.).
	// In tmux, requires: set -g allow-passthrough on
	Sixel
)

// RenderOptions controls the terminal image output.
type RenderOptions struct {
	Width  int          // character columns
	Height int          // character rows
	Format RenderFormat
}

// DefaultGridOptions returns options suitable for a card list thumbnail.
func DefaultGridOptions() RenderOptions {
	return RenderOptions{Width: 14, Height: 7, Format: Symbols}
}

// DefaultDetailOptions returns options suitable for a full card portrait.
func DefaultDetailOptions() RenderOptions {
	return RenderOptions{Width: 60, Height: 40, Format: Sixel}
}

// RenderPortrait renders a PNG image to terminal output using chafa.
// Returns the ANSI/sixel escape string ready to print directly.
func RenderPortrait(imagePath string, opts RenderOptions) (string, error) {
	if _, err := exec.LookPath("chafa"); err != nil {
		return "", fmt.Errorf("chafa not found — install with: apk add chafa")
	}

	size := fmt.Sprintf("%dx%d", opts.Width, opts.Height)

	var args []string
	if opts.Format == Sixel {
		args = []string{
			"--format", "sixel",
			"--colors", "full",
			"--color-space", "rgb",
			"--dither", "ordered",
			"--optimize", "9",
			"--size", size,
		}
		// In tmux, sixel needs passthrough to reach the outer terminal
		if os.Getenv("TMUX") != "" {
			args = append(args, "--passthrough", "tmux")
		}
	} else {
		args = []string{
			"--format", "symbols",
			"--colors", "full",
			"--color-space", "rgb",
			"--symbols", "block+border+extra+stipple",
			"--optimize", "9",
			"--size", size,
		}
	}
	args = append(args, imagePath)

	out, err := exec.Command("chafa", args...).Output()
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
