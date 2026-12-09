# Flashcards: JSON and Encoding

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## Which struct fields does `encoding/json` encode?

Only **exported** (capitalized) fields.

## What does `` `json:"name,omitempty"` `` do?

Uses the key `name`, and **omits** the field when it holds its zero value.

## What does the tag `` `json:"-"` `` do?

Excludes the field from JSON entirely.

## `json.Marshal` vs `json.NewEncoder(w).Encode`?

`Marshal` builds a `[]byte` in memory; `Encoder` **streams** to an `io.Writer`.

## What do JSON numbers become when you decode into `any`?

`float64`. Use `Decoder.UseNumber()` to keep them as `json.Number`.

## How do you customize how a type is encoded?

Implement `MarshalJSON() ([]byte, error)` and/or `UnmarshalJSON([]byte) error`.
