# Generating Flashcard Decks with Claude

This file explains how to use Claude to generate flashcard decks that can be imported into flashy.

## How to use this

Share this repo with Claude and say something like:

> "Read GENERATE.md and create a flashcard deck about [topic]."

Claude will output a JSON file you can save and import with:

```bash
flashy add --from deck.json
```

---

## Deck format

Decks are JSON files with the following structure:

```json
{
  "deck_name": "Your Deck Name",
  "cards": [
    {
      "question": "What is X?",
      "answer": "X is Y."
    },
    {
      "question": "What does Z do?",
      "answer": "Z does W."
    }
  ]
}
```

### Rules
- `deck_name` is required and must be a non-empty string
- `cards` is an array of objects, each with a `question` and `answer` string
- Both `question` and `answer` are required on every card
- Do not include a `rating` field — flashy manages that automatically during study sessions

---

## Instructions for Claude

When asked to generate a deck:

1. Output **only** the raw JSON — no markdown code fences, no explanation before or after
2. Use clear, concise questions — one concept per card
3. Keep answers short and direct — one or two sentences max
4. Aim for **15–30 cards** unless told otherwise
5. Use a descriptive `deck_name` that reflects the topic (e.g. `"Go Interfaces"`, `"HTTP Status Codes"`)
6. Prefer specific, testable questions over vague ones

**Good card:**
```json
{ "question": "What does the defer keyword do in Go?", "answer": "Defers execution of a function until the surrounding function returns." }
```

**Bad card:**
```json
{ "question": "Tell me about Go.", "answer": "Go is a programming language made by Google." }
```
