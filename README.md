# nexus-charcard

> Reusable Go package for reading, writing and rendering chara_card_v2 PNG character cards.

Part of the NeXuS stack. Import into any Go app to get full character card support in one line.

## Install

```bash
go get github.com/hackenstacks/nexus-charcard
```

## Usage

```go
import charcard "github.com/hackenstacks/nexus-charcard"

// Load a character card from PNG
card, err := charcard.LoadFromPNG("~/ai-characters/AILI.png")

// Get the combined system prompt (replaces {{char}} and {{user}})
prompt := card.SystemPrompt("Anon")

// Render portrait in terminal — symbols (fast, TUI-safe)
art, err := charcard.RenderPortrait(card.SourcePath, charcard.DefaultGridOptions())
fmt.Print(art)

// Render portrait in terminal — sixel (photo quality, detail view)
art, err = charcard.RenderPortrait(card.SourcePath, charcard.DefaultDetailOptions())
fmt.Print(art)

// List all cards in a directory
cards, err := charcard.ListCards("~/ai-characters")

// Export as aichat role
roleContent := card.ToAichatRole("Anon")
os.WriteFile("~/.config/aichat/roles/aili.md", []byte(roleContent), 0644)

// Save edits back to PNG (non-destructive — image unchanged)
card.Data.Description = "Updated description"
err = card.SaveToPNG(card.SourcePath)

// Export as JSON
jsonBytes, err := card.ToJSON()
```

## API

| Function | Description |
|---|---|
| `LoadFromPNG(path)` | Load chara_card_v2 data from PNG tEXt chunk |
| `ListCards(dir)` | Scan directory, return all valid PNG cards |
| `card.SaveToPNG(path)` | Write edits back into PNG (image unchanged) |
| `card.SystemPrompt(user)` | Combined prompt from all fields, placeholders replaced |
| `card.ToAichatRole(user)` | Ready-to-write aichat `.md` role content |
| `card.ToJSON()` | Full card as JSON |
| `RenderPortrait(path, opts)` | Terminal image via chafa (symbols or sixel) |
| `DefaultGridOptions()` | 18×9 symbols — for card grid thumbnails |
| `DefaultDetailOptions()` | 40×22 sixel — for full portrait view |

## Format Support

- **chara_card_v2** (SillyTavern / TavernAI spec)
- **chara_card_v1** (legacy, auto-detected)
- PNG tEXt and iTXt chunks
- base64-encoded JSON payload

## Requirements

- Go 1.21+
- `chafa` for image rendering (`apk add chafa` / `brew install chafa`)

## Part of NeXuS

```
nexus-charcard  ← this package (card I/O + render)
    ↓
char-gen-cli    ← TUI: browse cards, chat, AI-to-AI, generate
    ↓
nexus-charcard used by any other Go app in the stack
```

*Sane · Simple · Secure · Stealthy · Beautiful*

---

## Author

**Anon** — NeXuS founder

- **GitHub:** [@hackenstacks](https://github.com/hackenstacks)
- **Email:** [hackenstacks@gmail.com](mailto:hackenstacks@gmail.com)
