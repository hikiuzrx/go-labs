# Flashcards: Structs

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What happens when you assign one struct variable to another?

All fields are **copied**. Structs are value types, so the two variables are independent afterwards.

## Is struct embedding inheritance?

No, it's **composition**. The embedded type's fields and methods are *promoted* so you can access them directly, but there's no subtype relationship.

## When can two structs be compared with `==`?

When **every field is comparable**. A slice, map or func field makes the struct non-comparable.

## What is an anonymous struct, and when is it handy?

A struct type declared inline, like `struct{ X, Y int }{1, 2}`. It's handy for one-off groupings and table-driven tests.

## What are struct tags used for?

Metadata strings like `` `json:"name,omitempty"` `` that packages read through reflection to control encoding.

## Why pass a `*MyStruct` instead of `MyStruct` to a function?

To let the function **mutate** the caller's struct, or to avoid copying a large struct.
