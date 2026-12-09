# Flashcards: Reflection

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What are the two entry points of `reflect`?

`reflect.TypeOf(x)` (a `Type`) and `reflect.ValueOf(x)` (a `Value`).

## Kind vs Type: what's the difference?

`Type` is the exact type (`main.UserID`); `Kind` is its underlying category (`int`, `struct`, `ptr`…).

## Why can't `reflect.ValueOf(x).SetInt(5)` change `x`?

`ValueOf(x)` holds a **copy**, so it's not settable. Use `reflect.ValueOf(&x).Elem()`.

## How do you read a struct field's tag with reflection?

`t.Field(i).Tag.Get("json")` on the struct's `reflect.Type`.

## Why does `encoding/json` cache reflection results?

Reflection is **slow**, so it computes each type's field layout once and reuses it.

## State the first of Pike's laws of reflection.

Reflection goes from an **interface value** to a reflection object.
