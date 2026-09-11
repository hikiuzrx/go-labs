package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// net/http is built on two ideas:
//
//	type Handler interface { ServeHTTP(w http.ResponseWriter, r *http.Request) }
//
// A Handler is anything that can respond to an HTTP request. Routing
// (ServeMux), middleware, and the server itself are all just things that
// implement -- or wrap -- this one-method interface. Nothing here needs a
// framework.

// === 1. The simplest possible handler ===

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "hello, %s\n", r.URL.Query().Get("name"))
}

// === 2. ServeMux: routing by path ===
//
// http.NewServeMux() matches request paths to handlers. It's an
// http.Handler itself -- which is why it can be passed straight to
// http.Server or wrapped by middleware in section 3.

func echoHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	defer r.Body.Close() // every response/request Body must be closed -- it's a live connection
	if err != nil {
		http.Error(w, "could not read body", http.StatusBadRequest)
		return
	}
	w.Write(body)
}

func notFoundJSONHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json") // headers must be set BEFORE WriteHeader/Write
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprint(w, `{"error":"no such resource"}`)
}

// === 3. Middleware: func(Handler) Handler ===
//
// A middleware takes a Handler and returns a new Handler that wraps it --
// do something, call the original, do something else. Stacking middleware
// is just nested function calls, no special framework support needed.

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r) // hand off to the wrapped handler
		fmt.Printf("  [log] %s %s -> %s\n", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	fmt.Println("--- 1/2. handlers + ServeMux routing ---")

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", helloHandler)
	mux.HandleFunc("/echo", echoHandler)
	mux.HandleFunc("/missing", notFoundJSONHandler)

	// === 3. wrap the whole mux in middleware ===
	handler := withLogging(mux)

	// net.Listen("tcp", ":0") asks the OS for any free port -- avoids
	// hardcoding a port that might already be in use on this machine.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println("listen error:", err)
		return
	}

	server := &http.Server{Handler: handler}
	go server.Serve(listener) // http.Server.Serve blocks, so run it on its own goroutine

	baseURL := "http://" + listener.Addr().String()
	fmt.Println("server listening on", baseURL)

	// === 4. the client side: http.Client, always with a timeout ===
	//
	// The zero-value http.Client has NO timeout -- a hung server would hang
	// your program forever. Always set one.
	client := &http.Client{Timeout: 5 * time.Second}

	fmt.Println("\n--- 4. GET request ---")
	resp, err := client.Get(baseURL + "/hello?name=gopher")
	if err != nil {
		fmt.Println("GET error:", err)
	} else {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close() // ALWAYS close a response Body -- leaking it leaks the connection
		fmt.Printf("status=%d body=%q\n", resp.StatusCode, string(body))
	}

	fmt.Println("\n--- 4. POST request with a body ---")
	req, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodPost,
		baseURL+"/echo",
		nil,
	)
	if err == nil {
		req.Body = io.NopCloser(strings.NewReader("bounced back"))
		resp, err = client.Do(req)
		if err != nil {
			fmt.Println("POST error:", err)
		} else {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			fmt.Printf("status=%d body=%q\n", resp.StatusCode, string(body))
		}
	}

	// === 5. headers and non-200 status codes ===
	fmt.Println("\n--- 5. a 404 with a custom Content-Type ---")
	resp, err = client.Get(baseURL + "/missing")
	if err != nil {
		fmt.Println("GET error:", err)
	} else {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("status=%d content-type=%s body=%s\n",
			resp.StatusCode, resp.Header.Get("Content-Type"), body)
	}
	fmt.Println("empty commit")
	// === 6. graceful shutdown ===
	//
	// server.Close() drops connections immediately. server.Shutdown(ctx)
	// stops accepting new connections but lets in-flight ones finish, up to
	// the context's deadline -- the right choice for a real service.
	fmt.Println("\n--- 6. graceful shutdown ---")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		fmt.Println("shutdown error:", err)
		return
	}
	fmt.Println("server shut down cleanly")
}
