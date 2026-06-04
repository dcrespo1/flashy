# flashy

A minimal CLI flashcard tool for studying fast.

## Installation

Requires [Go](https://go.dev/) and [Task](https://taskfile.dev/).

```bash
task build
sudo mv build/flashy /usr/local/bin/
```

## Setup

```bash
flashy init
```

## Commands

| Command | Description |
|---|---|
| `flashy create <deck>` | Create a new deck |
| `flashy add <deck>` | Add cards to a deck interactively |
| `flashy add --from <file.json>` | Import a deck from a JSON file |
| `flashy study <deck>` | Study a deck |
| `flashy list` | List all decks |
| `flashy list <deck>` | List all cards in a deck |
| `flashy edit <deck> <index>` | Edit a card by index |
| `flashy delete deck <deck>` | Delete a deck |
| `flashy delete card <deck> <index>` | Delete a card by index |
| `flashy dump <deck> <path>` | Export a deck to a JSON file |
