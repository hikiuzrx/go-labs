package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"
)

// ---------------------------------------------------------------------------
//  1. defer runs LIFO: the *last* deferred call runs *first*, like a stack.
//
// ---------------------------------------------------------------------------
func deferOrderExample() {
	fmt.Println("function body: start")
	for i := 1; i <= 3; i++ {
		defer fmt.Println("deferred:", i)
	}
	fmt.Println("function body: end")
	// output order: end, then deferred 3, 2, 1
}

// ---------------------------------------------------------------------------
//  2. A deferred call's ARGUMENTS are evaluated immediately, at the defer
//     statement itself -- only the call is postponed, not the evaluation.
//     A deferred closure is different: it captures the variable, so it sees
//     whatever value the variable holds when the closure finally runs.
//
// ---------------------------------------------------------------------------
func deferArgumentEvaluationExample() {
	x := 1
	defer fmt.Println("deferred call, x evaluated now ->", x) // locks in 1
	x = 2
	fmt.Println("live x ->", x)

	y := 1
	defer func() { fmt.Println("deferred closure, y read later ->", y) }() // sees final y
	y = 2
	fmt.Println("live y ->", y)
}

// ---------------------------------------------------------------------------
//  3. A deferred closure can mutate a NAMED return value after `return` has
//     already run, before the caller actually sees it. This is exactly the
//     mechanism §7 uses to turn a panic into a returned error.
//
// ---------------------------------------------------------------------------
func deferModifiesNamedReturn() (result int) {
	defer func() { result *= 10 }() // runs after "return 4", before the caller gets it
	return 4
}

// ---------------------------------------------------------------------------
//  4. defer in a loop: every iteration schedules another call, but NONE of
//     them run until the whole function returns -- not at the end of each
//     iteration. Deferring cleanup (files, locks) inside a loop means every
//     resource stays held until the function exits, not until it's done
//     with each one individually.
//
// ---------------------------------------------------------------------------
type resource struct{ id int }

func (r resource) close() { fmt.Println("  closing resource", r.id) }

func deferInLoopExample() {
	fmt.Println("acquiring 3 resources in a loop")
	for i := 1; i <= 3; i++ {
		r := resource{id: i}
		fmt.Println("  acquired resource", r.id)
		defer r.close() // piles up -- none of these run until this function returns
	}
	fmt.Println("all 3 resources are STILL open here, right before returning")
}

// ---------------------------------------------------------------------------
//  5. panic unwinds the stack one frame at a time, running each frame's
//     deferred calls on the way out, until something calls recover() (or it
//     reaches the top and crashes the program). Three stacked calls show the
//     trace: each function's "never reached" line proves execution jumped
//     straight to its defer instead of continuing normally.
//
// ---------------------------------------------------------------------------
func stepC() {
	defer fmt.Println("  stepC: deferred cleanup runs")
	fmt.Println("  stepC: about to panic")
	panic("something went wrong in stepC")
}

func stepB() {
	defer fmt.Println("  stepB: deferred cleanup runs")
	fmt.Println("  stepB: calling stepC")
	stepC()
	fmt.Println("  stepB: never reached, stepC panicked")
}

func stepA() {
	defer fmt.Println("  stepA: deferred cleanup runs")
	fmt.Println("  stepA: calling stepB")
	stepB()
	fmt.Println("  stepA: never reached, stepB panicked")
}

func panicUnwindExample() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("panicUnwindExample: recovered ->", r)
		}
	}()
	stepA()
}

// ---------------------------------------------------------------------------
//  6. recover() only has an effect when called DIRECTLY by a deferred
//     function -- the function invoked by the `defer` statement itself, not
//     some other function it goes on to call. Two versions, side by side.
//
// ---------------------------------------------------------------------------
func attemptRecoverDirectly() {
	// this function IS the deferred call -- recover() here is "direct".
	if r := recover(); r != nil {
		fmt.Println("  attemptRecoverDirectly: caught ->", r)
	}
}

func triggerWithDirectRecover() {
	defer attemptRecoverDirectly() // works: attemptRecoverDirectly is itself deferred
	panic("boom from triggerWithDirectRecover")
}

func attemptRecoverIndirectly() {
	// called FROM a deferred closure, one frame too deep -- recover() here
	// can no longer see the panic and returns nil.
	r := recover()
	fmt.Println("  attemptRecoverIndirectly: recover() returned ->", r)
}

func triggerWithIndirectRecover() {
	defer func() {
		attemptRecoverIndirectly() // BUG: recover() is one call too far away
	}()
	panic("boom from triggerWithIndirectRecover")
}

func recoverMustBeDirectExample() {
	fmt.Println("correct: defer the function that calls recover() itself")
	triggerWithDirectRecover()
	fmt.Println("execution continues normally, panic was stopped")

	fmt.Println("incorrect: defer a closure that calls a helper which calls recover()")
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recoverMustBeDirectExample: outer defer caught the escaped panic ->", r)
		}
	}()
	triggerWithIndirectRecover()
	fmt.Println("never printed: the panic already unwound past this line")
}

// ---------------------------------------------------------------------------
//  7. The idiomatic use of recover(): convert a panic back into an ordinary
//     error at a function/API boundary, so a misbehaving call can't take
//     down its caller. Combines §3 (mutating a named return) with recover().
//
// ---------------------------------------------------------------------------
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()
	result = a / b // panics with "integer divide by zero" when b == 0
	return result, nil
}

func recoverAtBoundaryExample() {
	if r, err := safeDivide(10, 2); err != nil {
		fmt.Println("10 / 2 -> error:", err)
	} else {
		fmt.Println("10 / 2 ->", r)
	}

	if r, err := safeDivide(10, 0); err != nil {
		fmt.Println("10 / 0 -> error:", err)
	} else {
		fmt.Println("10 / 0 ->", r)
	}
}

// ---------------------------------------------------------------------------
//  8. recover() is per-goroutine. A deferred recover protects the goroutine
//     it's declared in, full stop -- it doesn't matter whether that
//     goroutine is main or spawned, and no OTHER goroutine's recover (not
//     even main's) can catch a panic unwinding through it.
//
// ---------------------------------------------------------------------------
func recoverInWorkerGoroutineExample() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("  worker goroutine recovered its own panic ->", r)
			}
		}()
		panic("boom inside worker goroutine")
	}()
	wg.Wait()
	fmt.Println("main goroutine: worker panicked and recovered on its own, main was never at risk")
}

// unrecoveredGoroutinePanicCrashesProcess demonstrates the other side: a
// goroutine that panics WITHOUT recovering itself takes down the entire
// process, no matter what recover() calls exist elsewhere -- including in
// main. Actually crashing this program would end the demo, so this re-execs
// the same binary with a hidden flag that does the crashing in a child
// process, then reports what happened to it.
const crashDemoFlag = "--internal-goroutine-panic-demo"

func unrecoveredGoroutinePanicCrashesProcess() {
	fmt.Println("main goroutine: has its own recover(), but that can't help a DIFFERENT goroutine")

	cmd := exec.Command(os.Args[0], crashDemoFlag)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	runErr := cmd.Run()

	fmt.Println("  --- child process output ---")
	fmt.Print(out.String())
	fmt.Println("  --- end child process output ---")
	fmt.Printf("child process result: %v (non-nil means it crashed, exactly as expected)\n", runErr)
}

func runGoroutinePanicDemoChild() {
	defer func() {
		// This recover lives in the child's MAIN goroutine. It has no
		// effect on the OTHER goroutine below -- recover only ever sees
		// panics unwinding through its own goroutine's call stack.
		if r := recover(); r != nil {
			fmt.Println("this never prints: main's recover cannot reach another goroutine's panic ->", r)
		}
	}()

	go func() {
		panic("unrecovered panic in a background goroutine")
	}()

	time.Sleep(1 * time.Second) // the goroutine above crashes the process well before this returns
	fmt.Println("this never prints either: the process crashed before this line")
}

func main() {
	// hidden re-exec path for §8's crash demo -- see unrecoveredGoroutinePanicCrashesProcess
	if len(os.Args) > 1 && os.Args[1] == crashDemoFlag {
		runGoroutinePanicDemoChild()
		return
	}

	fmt.Println("--- 1. defer runs LIFO ---")
	deferOrderExample()

	fmt.Println("\n--- 2. defer argument evaluation timing ---")
	deferArgumentEvaluationExample()

	fmt.Println("\n--- 3. defer modifying a named return value ---")
	fmt.Println("deferModifiesNamedReturn() ->", deferModifiesNamedReturn())

	fmt.Println("\n--- 4. defer in a loop ---")
	deferInLoopExample()

	fmt.Println("\n--- 5. panic unwinding through three stacked defers ---")
	panicUnwindExample()

	fmt.Println("\n--- 6. recover() must be called directly by the deferred function ---")
	recoverMustBeDirectExample()

	fmt.Println("\n--- 7. recover() at an API boundary: panic -> error ---")
	recoverAtBoundaryExample()

	fmt.Println("\n--- 8a. recover() protects its own goroutine, even if not main ---")
	recoverInWorkerGoroutineExample()

	fmt.Println("\n--- 8b. an unrecovered panic in any goroutine kills the whole process ---")
	unrecoveredGoroutinePanicCrashesProcess()
}
