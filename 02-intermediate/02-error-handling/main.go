package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// Error handling in Go is deliberately boring: there are no exceptions in the
// try/catch sense. An error is just an ordinary value that a function returns
// alongside its result, and the *caller* is responsible for inspecting it. The
// whole design rests on one tiny interface from the standard library:
//
//	type error interface {
//	    Error() string
//	}
//
// Anything with an `Error() string` method IS an error. That's the entire
// contract. Everything below -- sentinel errors, wrapping, custom types,
// errors.Is/As, panic/recover -- is built on top of that one method.

// === 1. The error interface and creating errors ===
//
// Two stdlib helpers cover the vast majority of "just make me an error" needs:
//   errors.New("msg")        -> a static error with a fixed message
//   fmt.Errorf("...%v", x)   -> a formatted error, built from other values
//
// Both return a value satisfying the `error` interface. The zero value of an
// error is nil, and nil conventionally means "no error / success".

func divide(a, b float64) (float64, error) {
	if b == 0 {
		// errors.New allocates a trivial *errorString under the hood.
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func demoBasics() {
	fmt.Println("--- 1. creating & checking errors ---")

	// The canonical Go idiom: call, then immediately check `if err != nil`.
	// The result is only meaningful once you've confirmed err is nil.
	if q, err := divide(10, 2); err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("10 / 2 =", q)
	}

	if _, err := divide(1, 0); err != nil {
		// Printing an error calls its Error() method to produce the string.
		fmt.Println("error:", err)
	}
}

// === 2. Sentinel errors and errors.Is ===
//
// A "sentinel" is a predeclared, exported error value that callers can compare
// against to detect a *specific* condition -- e.g. io.EOF, sql.ErrNoRows.
// Convention: name them ErrXxx and declare them as package-level vars.
//
// Callers must NOT compare with `==` once errors get wrapped (see section 4);
// use errors.Is, which walks the whole wrap chain looking for a match.

var (
	ErrNotFound     = errors.New("item not found")
	ErrPermission   = errors.New("permission denied")
	ErrInvalidInput = errors.New("invalid input")
)

func lookup(id int) (string, error) {
	switch id {
	case 1:
		return "widget", nil
	case 2:
		return "", ErrPermission
	default:
		return "", ErrNotFound
	}
}

func demoSentinel() {
	fmt.Println("--- 2. sentinel errors & errors.Is ---")

	for _, id := range []int{1, 2, 99} {
		name, err := lookup(id)
		switch {
		case err == nil:
			fmt.Printf("id %d -> %q\n", id, name)
		case errors.Is(err, ErrNotFound):
			fmt.Printf("id %d -> not found, will create default\n", id)
		case errors.Is(err, ErrPermission):
			fmt.Printf("id %d -> access denied, escalate\n", id)
		default:
			fmt.Printf("id %d -> unexpected: %v\n", id, err)
		}
	}
}

// === 3. Custom error types and errors.As ===
//
// When you need to carry structured DATA with the failure (a field name, a
// status code, the offending value), define a type that implements error.
// Callers recover that data with errors.As, which finds the first error in the
// chain matching the target's type and assigns it.
//
// Note: use a POINTER receiver + &ValidationError{...} so the type has a stable
// identity, and so errors.As can target *ValidationError.

type ValidationError struct {
	Field string
	Value any
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed on %q (value %v): %s", e.Field, e.Value, e.Msg)
}

func validateAge(raw string) (int, error) {
	age, err := strconv.Atoi(raw)
	if err != nil {
		return 0, &ValidationError{Field: "age", Value: raw, Msg: "not a number"}
	}
	if age < 0 || age > 150 {
		return 0, &ValidationError{Field: "age", Value: age, Msg: "out of range 0..150"}
	}
	return age, nil
}

func demoCustomType() {
	fmt.Println("--- 3. custom error types & errors.As ---")

	for _, raw := range []string{"42", "abc", "999"} {
		age, err := validateAge(raw)
		if err == nil {
			fmt.Printf("%q -> age %d\n", raw, age)
			continue
		}

		// errors.As unpacks the concrete type so we can read its fields.
		var ve *ValidationError
		if errors.As(err, &ve) {
			fmt.Printf("%q -> bad field %q: %s\n", raw, ve.Field, ve.Msg)
		} else {
			fmt.Printf("%q -> %v\n", raw, err)
		}
	}
}

// === 4. Wrapping errors with %w (context without losing the cause) ===
//
// As an error travels up the call stack, each layer should ADD context ("what
// was I trying to do?") without discarding the original cause. fmt.Errorf with
// the special %w verb wraps an error: the message is decorated, but the inner
// error stays reachable via errors.Unwrap / errors.Is / errors.As.
//
//   %v -> formats the error's text, but breaks the chain (cause is lost)
//   %w -> formats the text AND keeps the cause linked (chain preserved)

func loadConfig(id int) (string, error) {
	val, err := lookup(id)
	if err != nil {
		// Wrap: preserves ErrNotFound underneath while explaining the context.
		return "", fmt.Errorf("loadConfig(%d): %w", id, err)
	}
	return val, nil
}

func startService(id int) error {
	_, err := loadConfig(id)
	if err != nil {
		return fmt.Errorf("startService: %w", err) // wrap again -> 2-deep chain
	}
	return nil
}

func demoWrapping() {
	fmt.Println("--- 4. wrapping with %w & unwrapping ---")

	err := startService(99)
	fmt.Println("full message:", err)
	// -> "startService: loadConfig(99): item not found"

	// errors.Is sees through BOTH wrap layers to the sentinel at the bottom.
	fmt.Println("Is ErrNotFound?", errors.Is(err, ErrNotFound))

	// Manually peel the onion one layer at a time with errors.Unwrap.
	for e := err; e != nil; e = errors.Unwrap(e) {
		fmt.Println("  layer:", e)
	}
}

// === 5. Joining multiple errors (errors.Join, Go 1.20+) ===
//
// Sometimes an operation collects several independent failures (validating a
// whole form, closing many resources). errors.Join bundles them into one
// error; nil inputs are skipped, and errors.Is/As match against ANY member.

func validateForm(name, age string) error {
	var errs []error
	if name == "" {
		errs = append(errs, fmt.Errorf("%w: name is empty", ErrInvalidInput))
	}
	if _, err := validateAge(age); err != nil {
		errs = append(errs, err)
	}
	// errors.Join returns nil if every element is nil -> clean success path.
	return errors.Join(errs...)
}

func demoJoin() {
	fmt.Println("--- 5. errors.Join (aggregate failures) ---")

	err := validateForm("", "abc")
	if err != nil {
		fmt.Println("form invalid:")
		fmt.Println(err) // Join prints each error on its own line

		fmt.Println("contains ErrInvalidInput?", errors.Is(err, ErrInvalidInput))
		var ve *ValidationError
		fmt.Println("contains *ValidationError?", errors.As(err, &ve))
	}

	if err := validateForm("Ada", "30"); err == nil {
		fmt.Println("valid form -> Join returned nil")
	}
}

// === 6. defer, panic, and recover ===
//
// panic is NOT the normal error mechanism -- reserve it for truly
// unrecoverable / programmer-error situations (impossible state, nil map
// write, out-of-range index). A panic unwinds the stack, running deferred
// functions on the way up, and crashes the program unless a deferred recover()
// catches it.
//
// recover() only works INSIDE a deferred function. The idiomatic use is to
// convert a panic at an API boundary back into an ordinary error return, so a
// misbehaving subsystem can't take down the whole process.

func safeParse(raw string) (n int, err error) {
	// Named return `err` lets the deferred closure set the function's result.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()

	if raw == "boom" {
		panic("simulated catastrophic failure")
	}
	return strconv.Atoi(raw)
}

func demoPanicRecover() {
	fmt.Println("--- 6. defer / panic / recover ---")

	// defer also runs LIFO -- useful for guaranteed cleanup regardless of path.
	defer fmt.Println("  (this deferred line prints last)")

	for _, raw := range []string{"7", "boom", "nope"} {
		n, err := safeParse(raw)
		if err != nil {
			fmt.Printf("  %q -> handled error: %v\n", raw, err)
		} else {
			fmt.Printf("  %q -> %d\n", raw, n)
		}
	}
}

// === 7. Putting it together: errors at the program boundary ===
//
// At the very top of the program (main, or a request handler) you finally DO
// something about the error: log it, translate it to an exit code / HTTP
// status, and decide whether to continue. This is where the wrap chain pays
// off -- one errors.Is/As call classifies a failure that bubbled up through
// many layers.

func run() error {
	if err := startService(2); err != nil { // id 2 -> ErrPermission, wrapped
		return fmt.Errorf("run: %w", err)
	}
	return nil
}

func demoBoundary() {
	fmt.Println("--- 7. handling at the boundary ---")

	err := run()
	if err == nil {
		fmt.Println("all good")
		return
	}

	switch {
	case errors.Is(err, ErrPermission):
		fmt.Println("classified as PERMISSION issue -> would exit code 77")
	case errors.Is(err, ErrNotFound):
		fmt.Println("classified as NOT FOUND -> would exit code 44")
	default:
		fmt.Println("unclassified -> would exit code 1")
	}
	// In a real program this might be: os.Exit(77). We only demo the wiring;
	// os is imported so you can see where the real exit would go.
	_ = os.Stdout
}

func main() {
	demoBasics()
	fmt.Println()
	demoSentinel()
	fmt.Println()
	demoCustomType()
	fmt.Println()
	demoWrapping()
	fmt.Println()
	demoJoin()
	fmt.Println()
	demoPanicRecover()
	fmt.Println()
	demoBoundary()
}
