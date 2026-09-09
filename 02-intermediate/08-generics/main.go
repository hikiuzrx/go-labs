package main

import (
	"cmp"
	"fmt"
)

// Generics (Go 1.18+) let you write functions and types that work over many
// concrete types while staying fully type-checked at COMPILE time -- no
// interface{}, no type assertions, no runtime overhead from boxing.
//
// A type parameter list in [T Constraint] says: "T can be any type that
// satisfies Constraint". The compiler then generates a specialized version of
// the function/type for every concrete type it's actually used with
// (monomorphization) -- similar to how templates work in C++/Rust, but with a
// much smaller, more restrictive constraint model.

// === 1. Basic syntax: generic functions & generic types ===
//
// `any` is an alias for `interface{}` -- it means "no constraint, any type is
// fine". A generic function/type is instantiated per call site; the compiler
// infers T from the argument unless you're explicit (Identity[string]("hi")).

func Identity[T any](value T) T {
	return value
}

type Box[T any] struct {
	Value T
}

func demoBasicSyntax() {
	fmt.Println("--- 1. basic syntax: generic functions & types ---")

	fmt.Println(Identity(42))      // T inferred as int
	fmt.Println(Identity("hello")) // T inferred as string
	fmt.Println(Identity[float64](3.14))

	b := Box[int]{Value: 10}
	s := Box[string]{Value: "boxed"}
	fmt.Println(b.Value, s.Value)
}

// === 2. Constraints: controlling what T can do ===
//
//   - any          -- no restriction, but then you can only do things every
//                     type supports (assign, pass around) -- no +, <, etc.
//   - comparable   -- supports == and != (needed for map keys)
//   - a union of types (int | float64) -- restricts T to that exact set and
//     lets you use their shared operators (+, <, ...)
//   - the stdlib "cmp" package ships cmp.Ordered, a ready-made constraint for
//     every type that supports <, <=, >, >= (ints, floats, strings).

func Add[T int | float64](a, b T) T {
	return a + b
}

func Min[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// A custom constraint interface groups a type set. The `~` before a type
// means "int, or any type whose UNDERLYING type is int" -- so a named type
// like `type Meters int` still satisfies the constraint.
type Number interface {
	~int | ~float64
}

func Sum[T Number](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}

func demoConstraints() {
	fmt.Println("--- 2. constraints ---")

	fmt.Println(Add(2, 3))            // int
	fmt.Println(Add(1.5, 2.25))       // float64
	fmt.Println(Min(10, 4))           // 4
	fmt.Println(Min("pear", "apple")) // "apple" -- strings are Ordered too

	type Meters float64
	distances := []Meters{5.5, 2.1, 10}
	fmt.Println("total distance:", Sum(distances)) // 17.6, Meters satisfies ~float64
}

// === 3. Generic data structures: Stack & Cache ===
//
// Generics remove the classic "one container type per element type" problem.
// One Stack[T] definition serves int stacks, string stacks, struct stacks...

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return last, true
}

// Cache needs TWO type parameters: K for the key (must be comparable, since
// it's a map key) and V for the value (any type is fine).
type Cache[K comparable, V any] struct {
	store map[K]V
}

func NewCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{store: make(map[K]V)}
}

func (c *Cache[K, V]) Set(key K, value V) { c.store[key] = value }
func (c *Cache[K, V]) Get(key K) (V, bool) {
	v, ok := c.store[key]
	return v, ok
}

func demoGenericDataStructures() {
	fmt.Println("--- 3. generic data structures: Stack & Cache ---")

	s := &Stack[string]{}
	s.Push("a")
	s.Push("b")
	s.Push("c")
	for {
		v, ok := s.Pop()
		if !ok {
			break
		}
		fmt.Print(v, " ")
	}
	fmt.Println()

	cache := NewCache[string, int]()
	cache.Set("score", 100)
	if v, ok := cache.Get("score"); ok {
		fmt.Println("cache[score] =", v)
	}
	if _, ok := cache.Get("missing"); !ok {
		fmt.Println("cache[missing] not found, as expected")
	}
}

// === 4. Map / Filter / Reduce: generic data pipelines ===
//
// These three are the textbook case for generics: the SHAPE of the operation
// (iterate, transform/keep/combine) never changes -- only the element type
// and the function passed in do. Map even needs TWO type parameters because
// the input and output element types can differ (here: int -> string).

func Map[T, R any](in []T, fn func(T) R) []R {
	out := make([]R, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}

func Filter[T any](in []T, keep func(T) bool) []T {
	var out []T
	for _, v := range in {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

func Reduce[T, R any](in []T, initial R, fn func(acc R, v T) R) R {
	acc := initial
	for _, v := range in {
		acc = fn(acc, v)
	}
	return acc
}

func demoMapFilterReduce() {
	fmt.Println("--- 4. generic Map / Filter / Reduce ---")

	nums := []int{1, 2, 3, 4, 5, 6}

	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Println("evens:", evens)

	labels := Map(evens, func(n int) string { return fmt.Sprintf("#%d", n) })
	fmt.Println("labels:", labels)

	total := Reduce(nums, 0, func(acc, n int) int { return acc + n })
	fmt.Println("sum via Reduce:", total)
}

// === 5. Repository pattern: one implementation, any entity type ===
//
// Before generics this either meant duplicating CRUD boilerplate per entity,
// or using interface{} and losing type safety on every Save/GetAll call site.

type Repository[T any] struct {
	items []T
}

func (r *Repository[T]) Save(item T) { r.items = append(r.items, item) }
func (r *Repository[T]) GetAll() []T { return r.items }
func (r *Repository[T]) Count() int  { return len(r.items) }

type User struct {
	Name string
}

func demoRepositoryPattern() {
	fmt.Println("--- 5. repository pattern ---")

	userRepo := &Repository[User]{}
	userRepo.Save(User{Name: "Alice"})
	userRepo.Save(User{Name: "Bob"})
	fmt.Println("users:", userRepo.GetAll(), "count:", userRepo.Count())

	nameRepo := &Repository[string]{}
	nameRepo.Save("standalone-repo-for-strings")
	fmt.Println("names:", nameRepo.GetAll())
}

// === 6. Compile-time polymorphism vs. runtime polymorphism ===
//
// Generics pick behavior at COMPILE time based on the concrete type -- there
// is no dynamic dispatch, no vtable lookup. Interfaces pick behavior at
// RUNTIME based on the concrete value stored in them. They solve different
// problems and are often used together: a generic function can still accept
// or return an interface type as its T.

type Shape interface {
	Area() float64
}

type Circle struct{ Radius float64 }

func (c Circle) Area() float64 { return 3.14159 * c.Radius * c.Radius }

type Square struct{ Side float64 }

func (s Square) Area() float64 { return s.Side * s.Side }

// TotalArea is generic over "any concrete type that implements Shape", but
// the actual Area() call is still an ordinary interface method call --
// runtime dispatch happens *inside* a compile-time-selected specialization.
func TotalArea[T Shape](shapes []T) float64 {
	var total float64
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

func demoCompileVsRuntimePolymorphism() {
	fmt.Println("--- 6. generics (compile-time) + interfaces (runtime) together ---")

	circles := []Circle{{Radius: 1}, {Radius: 2}}
	fmt.Printf("total circle area: %.2f\n", TotalArea(circles))

	squares := []Square{{Side: 3}, {Side: 4}}
	fmt.Printf("total square area: %.2f\n", TotalArea(squares))
}

// === 7. Pitfall: no operator overloading -- generics don't add any ===
//
// A type constrained to `Number` still only supports the operators its
// underlying type supports. A plain struct like Money supports NONE of them,
// no matter how it's constrained, because Go has no operator overloading.

type Money struct {
	Cents int
}

// This CANNOT be written generically as `a + b` for T Money -- it must be an
// explicit method or function, exactly as in code with no generics at all.
func AddMoney(a, b Money) Money {
	return Money{Cents: a.Cents + b.Cents}
}

func demoNoOperatorOverloading() {
	fmt.Println("--- 7. pitfall: generics don't grant operator overloading ---")

	total := AddMoney(Money{Cents: 150}, Money{Cents: 375})
	fmt.Printf("total: $%.2f\n", float64(total.Cents)/100)
}

func main() {
	demoBasicSyntax()
	fmt.Println()
	demoConstraints()
	fmt.Println()
	demoGenericDataStructures()
	fmt.Println()
	demoMapFilterReduce()
	fmt.Println()
	demoRepositoryPattern()
	fmt.Println()
	demoCompileVsRuntimePolymorphism()
	fmt.Println()
	demoNoOperatorOverloading()
}
