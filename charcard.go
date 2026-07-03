// Package nexuscharcard reads, writes and renders chara_card_v2 PNG character cards.
// Supports the standard used by TavernAI, SillyTavern and The Card Architect.
package nexuscharcard

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"strings"
)

// ── Data structures ───────────────────────────────────────────────────────────

// Card holds the full chara_card_v2 character data.
type Card struct {
	Spec        string    `json:"spec"`
	SpecVersion string    `json:"spec_version"`
	Data        *CardData `json:"data"`

	// source path, set when loaded from file
	SourcePath string `json:"-"`
}

// CardData holds the inner character fields.
type CardData struct {
	Name                   string            `json:"name"`
	Description            string            `json:"description"`
	Personality            string            `json:"personality"`
	Scenario               string            `json:"scenario"`
	SystemPrompt           string            `json:"system_prompt"`
	PostHistoryInstructions string           `json:"post_history_instructions"`
	FirstMes               string            `json:"first_mes"`
	MesExample             string            `json:"mes_example"`
	Creator                string            `json:"creator"`
	CreatorNotes           string            `json:"creator_notes"`
	CharacterVersion       string            `json:"character_version"`
	Tags                   []string          `json:"tags"`
	AlternateGreetings     []string          `json:"alternate_greetings"`
	Extensions             map[string]any    `json:"extensions"`
}

// ── PNG chunk I/O ─────────────────────────────────────────────────────────────

type pngChunk struct {
	Type []byte
	Data []byte
}

func readChunks(data []byte) ([]pngChunk, error) {
	if len(data) < 8 || string(data[:8]) != "\x89PNG\r\n\x1a\n" {
		return nil, fmt.Errorf("not a PNG file")
	}
	var chunks []pngChunk
	pos := 8
	for pos < len(data) {
		if pos+8 > len(data) {
			break
		}
		length := int(binary.BigEndian.Uint32(data[pos : pos+4]))
		ctype := data[pos+4 : pos+8]
		end := pos + 8 + length
		if end > len(data) {
			break
		}
		cdata := data[pos+8 : end]
		chunks = append(chunks, pngChunk{Type: ctype, Data: cdata})
		pos = end + 4 // skip CRC
	}
	return chunks, nil
}

func writeChunks(chunks []pngChunk) []byte {
	out := []byte("\x89PNG\r\n\x1a\n")
	for _, c := range chunks {
		buf := make([]byte, 4)
		binary.BigEndian.PutUint32(buf, uint32(len(c.Data)))
		out = append(out, buf...)
		out = append(out, c.Type...)
		out = append(out, c.Data...)
		crc := crc32.NewIEEE()
		crc.Write(c.Type)
		crc.Write(c.Data)
		binary.BigEndian.PutUint32(buf, crc.Sum32())
		out = append(out, buf...)
	}
	return out
}

func extractCharaChunk(chunks []pngChunk) (string, error) {
	for _, c := range chunks {
		ct := string(c.Type)
		if ct == "tEXt" || ct == "iTXt" {
			idx := 0
			for idx < len(c.Data) && c.Data[idx] != 0 {
				idx++
			}
			if idx >= len(c.Data) {
				continue
			}
			key := string(c.Data[:idx])
			if key == "chara" {
				return string(c.Data[idx+1:]), nil
			}
		}
	}
	return "", fmt.Errorf("no chara tEXt chunk found")
}

// ── Public API ────────────────────────────────────────────────────────────────

// LoadFromPNG reads a chara_card_v2 PNG and returns the decoded Card.
func LoadFromPNG(path string) (*Card, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading PNG: %w", err)
	}
	chunks, err := readChunks(data)
	if err != nil {
		return nil, err
	}
	b64, err := extractCharaChunk(chunks)
	if err != nil {
		return nil, err
	}
	jsonBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil {
		return nil, fmt.Errorf("decoding base64: %w", err)
	}
	var card Card
	if err := json.Unmarshal(jsonBytes, &card); err != nil {
		return nil, fmt.Errorf("parsing chara JSON: %w", err)
	}
	// Flatten v1 cards (no .data wrapper)
	if card.Data == nil {
		var flat CardData
		if err := json.Unmarshal(jsonBytes, &flat); err == nil {
			card.Data = &flat
		}
	}
	if card.Data == nil {
		return nil, fmt.Errorf("could not parse card data")
	}
	card.SourcePath = path
	return &card, nil
}

// SaveToPNG writes the card's chara data back into the PNG tEXt chunk.
// The image pixel data is never modified.
func (c *Card) SaveToPNG(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading PNG: %w", err)
	}
	chunks, err := readChunks(data)
	if err != nil {
		return err
	}

	jsonBytes, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("encoding chara JSON: %w", err)
	}
	b64 := base64.StdEncoding.EncodeToString(jsonBytes)
	newChunk := pngChunk{
		Type: []byte("tEXt"),
		Data: append([]byte("chara\x00"), []byte(b64)...),
	}

	// Remove old chara chunk
	var kept []pngChunk
	for _, ch := range chunks {
		ct := string(ch.Type)
		if (ct == "tEXt" || ct == "iTXt") && len(ch.Data) > 6 && string(ch.Data[:6]) == "chara\x00" {
			continue
		}
		kept = append(kept, ch)
	}
	// Insert after IHDR
	out := []pngChunk{kept[0], newChunk}
	out = append(out, kept[1:]...)
	return os.WriteFile(path, writeChunks(out), 0644)
}

// Name returns the character's name, falling back to the filename stem.
func (c *Card) Name() string {
	if c.Data != nil && c.Data.Name != "" {
		return c.Data.Name
	}
	return strings.TrimSuffix(c.SourcePath, ".png")
}

// SystemPrompt builds a combined system prompt from all relevant fields,
// replacing {{char}} and {{user}} placeholders.
func (c *Card) SystemPrompt(userName string) string {
	if c.Data == nil {
		return ""
	}
	name := c.Data.Name
	if userName == "" {
		userName = "the user"
	}
	replace := func(s string) string {
		s = strings.ReplaceAll(s, "{{char}}", name)
		s = strings.ReplaceAll(s, "{{user}}", userName)
		return strings.TrimSpace(s)
	}
	var parts []string
	for _, f := range []string{
		c.Data.Description,
		c.Data.Personality,
		c.Data.Scenario,
		c.Data.SystemPrompt,
		c.Data.PostHistoryInstructions,
	} {
		if v := replace(f); v != "" {
			parts = append(parts, v)
		}
	}
	return strings.Join(parts, "\n\n")
}

// ToAichatRole returns the content for an aichat .md role file.
func (c *Card) ToAichatRole(userName string) string {
	return c.SystemPrompt(userName)
}

// ToJSON returns the full card as pretty-printed JSON.
func (c *Card) ToJSON() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

// ListCards scans a directory and returns all valid PNG character cards.
func ListCards(dir string) ([]*Card, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var cards []*Card
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".png") {
			continue
		}
		card, err := LoadFromPNG(dir + "/" + e.Name())
		if err != nil {
			continue // skip non-card PNGs silently
		}
		cards = append(cards, card)
	}
	return cards, nil
}
