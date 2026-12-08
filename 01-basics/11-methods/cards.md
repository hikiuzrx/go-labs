# Flashcards: Methods

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What is a method, really?

A function with a **receiver**. `func (p Point) Dist()` is essentially `func Dist(p Point)` attached to the type.

## Value receiver vs pointer receiver: which can modify the original?

Only a **pointer receiver** (`func (p *Point)`). A value receiver gets a copy.

## Why can you call a pointer method on an addressable value, like `v.Scale()`?

Go **automatically takes the address**: `v.Scale()` becomes `(&v).Scale()`.

## Does `T` have the methods declared on `*T` in its method set?

No. `T`'s method set has only value-receiver methods; `*T` has both. This decides interface satisfaction.

## What does implementing `String() string` give you?

Your type satisfies `fmt.Stringer`, so `fmt.Println` and friends print it using your method.

## Can you define methods on a non-struct type?

Yes, on any named type you declare in the same package, e.g. `type Celsius float64`.
