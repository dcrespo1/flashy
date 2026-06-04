# flashy

A minimal CLI flashcard tool for studying fast.

## Installation

Requires [Go](https://go.dev/) and [Task](https://taskfile.dev/).

**Linux / WSL:**
```bash
task build
sudo install -m 755 ./build/flashy /usr/local/bin/flashy
```

**Windows (cross-compile from WSL):**
```bash
task build-windows
# then move build/flashy.exe to a folder on your PATH
```

## Setup

Run once to configure where your decks are stored:

```bash
flashy init
```

You'll be prompted for a decks directory. Press enter to accept the default (`~/.flashy/decks`).

## Typical workflow

```bash
# 1. Create a deck
flashy create go-basics

# 2. Add cards interactively
flashy add go-basics

# 3. Study
flashy study go-basics
```

## Commands

### `flashy create <deck>`

Creates a new empty deck.

```bash
flashy create go-basics
flashy create "world capitals"
```

Deck names are used as filenames, so keep them CLI-friendly (lowercase, hyphens instead of spaces).

---

### `flashy add <deck>`

Adds cards to an existing deck interactively. You'll be prompted for a question and answer, then asked if you want to add another.

```bash
flashy add go-basics
# Question: What does defer do?
# Answer: Schedules a function call to run when the surrounding function returns.
# Add another? (y/n):
```

---

### `flashy add --from <file.json>`

Imports a deck from a JSON file. If the deck name contains spaces or special characters, it is automatically sanitized to be CLI-compatible (e.g. `"Dogs: Breeds & Behavior"` becomes `dogs-breeds-and-behavior`).

```bash
flashy add --from ./example_decks/dogs.json
```

If a deck with the same name already exists, you'll be asked to overwrite it or provide a new name.

**JSON format:**
```json
{
  "deck_name": "My Deck",
  "cards": [
    { "question": "What is X?", "answer": "X is ..." },
    { "question": "What is Y?", "answer": "Y is ..." }
  ]
}
```

---

### `flashy study <deck>`

Opens an interactive TUI study session. Cards are shuffled on every run. Your ratings (`know` / `needs work`) are saved back to the deck when the session ends.

```bash
flashy study go-basics
```

**Controls:**
| Key | Action |
|---|---|
| `space` or `enter` | Reveal the answer |
| `k` | Mark as **know** and advance |
| `n` | Mark as **needs work** and advance |
| `q` or `ctrl+c` | Quit |

At the end of the session a results summary shows how many cards you knew vs. need more work on.

Running `flashy study` with no argument lists your available decks.

---

### `flashy list`

Lists all decks.

```bash
flashy list
```

### `flashy list <deck>`

Lists all cards in a deck with their index numbers. Use the index with `edit` and `delete card`.

```bash
flashy list go-basics
# [0] Q: What does defer do?
#     A: Schedules a function call to run ...
# [1] Q: What is a goroutine?
#     A: A lightweight thread managed by the Go runtime.
```

---

### `flashy edit <deck> <index>`

Edits a card in a deck by its index. Press enter to keep the existing value.

```bash
flashy edit go-basics 0
# Question [What does defer do?]: (press enter to keep)
# Answer [Schedules a function ...]: Updated answer here
```

---

### `flashy delete deck <deck>`

Deletes an entire deck. You'll be asked to confirm before anything is removed.

```bash
flashy delete deck go-basics
```

### `flashy delete card <deck> <index>`

Deletes a single card from a deck by its index.

```bash
flashy delete card go-basics 2
```

---

### `flashy dump <deck> <path>`

Exports a deck to a JSON file. Useful for sharing decks or backing them up.

```bash
flashy dump go-basics ./go-basics.json
```
