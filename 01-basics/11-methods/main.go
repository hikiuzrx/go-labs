package main

import "fmt"

// a method is just a function with a "receiver" -- the (name Type) between
// func and the method name. it's syntactic sugar: under the hood it's a
// regular function that takes the receiver as its first argument.
type Rectangle struct {
	Width, Height float64
}

// --- value receiver: gets a COPY of the Rectangle ---
// use this when the method only reads, never needs to mutate the caller's struct.
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// mutating through a value receiver only changes the copy -- pointless, but
// worth seeing once so the next method's behavior isn't a surprise.
func (r Rectangle) TryScaleByValue(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// --- pointer receiver: gets the ADDRESS of the caller's Rectangle ---
// use this when the method needs to mutate, or when the struct is large
// enough that copying it on every call would be wasteful.
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor // shorthand for (*r).Width *= factor
	r.Height *= factor
}

func (r *Rectangle) String() string {
	return fmt.Sprintf("Rectangle{%.1f x %.1f}", r.Width, r.Height)
}

// methods aren't limited to structs -- any named type defined in this
// package can have methods, including one based on a built-in type.
type Celsius float64

func (c Celsius) ToFahrenheit() float64 {
	return float64(c)*9/5 + 32
}

// --- method sets ---
// the "method set" of a type is the list of methods you can call on it.
//   - T's method set  : only methods with a value receiver (func (t T) ...)
//   - *T's method set : BOTH value-receiver and pointer-receiver methods
//
// this matters most for interface satisfaction: an interface requiring a
// pointer-receiver method is only satisfied by *T, never by T.
type Shape interface {
	Area() float64
}

type Scalable interface {
	Scale(factor float64)
}

func main() {
	// --- calling a value-receiver method: r is copied into Area() ---
	rect := Rectangle{Width: 3, Height: 4}
	fmt.Println("area:", rect.Area()) // 12

	// --- value receiver can't mutate the original ---
	rect.TryScaleByValue(2)
	fmt.Println("after TryScaleByValue(2):", rect) // unchanged: {3 4}

	// --- pointer receiver mutates the original ---
	rect.Scale(2)
	fmt.Println("after Scale(2):", rect) // {6 8}

	// note: we wrote rect.Scale(2), not (&rect).Scale(2). Go auto-takes the
	// address for you *because rect is addressable* (it's a local variable).
	// this is compiler sugar, not a language rule that erases the distinction.

	// --- addressability matters: not everything can have its address taken ---
	rects := []Rectangle{{1, 1}, {2, 2}}
	rects[0].Scale(10) // fine: rects[0] is addressable (indexing a slice)
	fmt.Println("rects[0] after Scale:", rects[0])

	// a map value is NOT addressable -- you can't call a pointer-receiver
	// method on it directly, and the line below would fail to compile:
	//   m := map[string]Rectangle{"a": {1, 1}}
	//   m["a"].Scale(10) // compile error: cannot call pointer method on m["a"]
	// this is because map internals can move entries around, so Go refuses
	// to hand out a stable address into one.

	// a literal is also not addressable -- can't take &Rectangle{1, 2} in one
	// step and call a pointer method on the temporary... except you actually
	// can via &Rectangle{...}, since & explicitly creates an addressable value:
	Rectangle{5, 6}.Area()      // fine: Area has a value receiver, no address needed
	(&Rectangle{5, 6}).Scale(2) // fine: explicit & gives Scale something to point at
	// but Rectangle{5, 6}.Scale(2) alone would NOT compile -- the literal itself
	// isn't addressable, and Go won't silently take its address for you.

	// --- method sets and interfaces ---
	var s Shape = rect // OK: Area has a value receiver, so Rectangle satisfies Shape
	fmt.Println("via interface:", s.Area())

	// var sc Scalable = rect       // COMPILE ERROR: Rectangle doesn't satisfy Scalable
	var sc Scalable = &rect // OK: *Rectangle's method set includes Scale
	sc.Scale(0.5)
	fmt.Println("after interface Scale(0.5):", rect) // {3 4} -- mutated through the interface

	// why: Rectangle's method set = {Area}. *Rectangle's method set = {Area, Scale, String}.
	// an interface can only be satisfied by a type whose method set is a superset
	// of the interface's. Scale has a pointer receiver, so only *Rectangle qualifies.

	// --- String() lets fmt auto-format the type (the Stringer interface) ---
	fmt.Println("stringer:", &rect) // uses *Rectangle.String(), not the default struct dump
	// fmt.Println(rect) would print "{3 4}" instead: String has a pointer
	// receiver, and fmt only calls it when it can see a *Rectangle.

	// --- methods on non-struct named types ---
	boiling := Celsius(100)
	fmt.Println("100C in F:", boiling.ToFahrenheit()) // 212

	// --- the practical rule of thumb ---
	// - if ANY method on the type needs a pointer receiver (to mutate, or to
	//   avoid copying something large), give ALL its methods pointer receivers.
	//   mixing value and pointer receivers on the same type is legal but
	//   inconsistent and trips people up at the interface-satisfaction step above.
	// - small, immutable value types (like Celsius here) are the exception --
	//   value receivers are natural for them.
}
