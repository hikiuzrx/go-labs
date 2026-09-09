package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// Everything in Go I/O boils down to two interfaces:
//
//	type Reader interface { Read(p []byte) (n int, err error) }
//	type Writer interface { Write(p []byte) (n int, err error) }
//
// A Reader is something you read bytes FROM. A Writer is something you write
// bytes TO. Behavior, not concrete type, is what matters -- *os.File,
// *bytes.Buffer, os.Stdout, and net.Conn all implement these the same way.

// === 1. Everything is a bunch of bytes ===

func demoBytesAreBytes() {
	fmt.Println("--- 1. everything is a bunch of bytes ---")

	str := "ana"
	fmt.Println(len(str)) // 3

	str = "世界"
	fmt.Println(len(str)) // 6, not 2 -- UTF-8 encodes each rune as 3 bytes

	fmt.Println([]byte("世界")) // the raw bytes underneath the string
}

// === 2. Readers and Writers: bytes.Buffer implements both ===

func demoReaderWriter() {
	fmt.Println("--- 2. Readers and Writers ---")

	var buf bytes.Buffer  // implements io.Reader AND io.Writer
	buf.WriteString("hi") // buf is a Writer here
	data, _ := io.ReadAll(&buf)
	fmt.Println(string(data)) // buf was a Reader here

	// A []byte alone does NOT implement Reader -- bytes.NewReader wraps one
	// when you only need read access, no write.
	r := bytes.NewReader([]byte("read-only bytes"))
	out, _ := io.ReadAll(r)
	fmt.Println(string(out))
}

// === 3. io.Copy: stream a Reader's contents into a Writer ===

func demoCopy() {
	fmt.Println("--- 3. io.Copy ---")

	var buf bytes.Buffer
	buf.WriteString("hello world\n")

	io.Copy(os.Stdout, &buf) // buf (Reader) -> os.Stdout (Writer)
}

// === 4. fmt.Fprint*: print straight to any Writer ===

func demoFprint() {
	fmt.Println("--- 4. fmt.Fprint* ---")

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "score=%d\n", 42) // on a *bytes.Buffer
	fmt.Print(buf.String())

	fmt.Fprintln(os.Stdout, "printed straight to stdout") // on *os.File
}

// === 5. io.ReadAll: fine for small data, wrong for huge data ===

func demoReadAll() {
	fmt.Println("--- 5. io.ReadAll ---")

	r := strings.NewReader("Hello World!")
	data, _ := io.ReadAll(r)
	fmt.Println(data)         // raw byte values
	fmt.Println(string(data)) // Hello World!

	// io.ReadAll allocates a buffer sized to the WHOLE input. Fine for 12
	// bytes; the wrong tool once "the whole input" might be gigabytes --
	// see demoChunkedReading / demoScanner below for the streaming version.
}

// === 6. Real files: os.Create / os.Open, always paired with Close ===

func demoFileBasics() (string, error) {
	fmt.Println("--- 6. real files: os.Create / os.Open ---")

	path := filepathJoinTemp("go-labs-file-io-demo.txt")

	f, err := os.Create(path) // create/truncate, read-write
	if err != nil {
		return "", err
	}
	fmt.Fprintln(f, "line one")
	fmt.Fprintln(f, "line two")
	fmt.Fprintln(f, "line three")
	if err := f.Close(); err != nil { // flush + release the fd
		return "", err
	}

	rf, err := os.Open(path) // open existing, read-only
	if err != nil {
		return "", err
	}
	defer rf.Close()

	content, err := io.ReadAll(rf) // small file: fine to read all at once
	if err != nil {
		return "", err
	}
	fmt.Print(string(content))

	// os.ReadFile/os.WriteFile shortcut the open+read+close dance entirely
	// for small files -- equivalent to what we just did by hand above.
	data, _ := os.ReadFile(path)
	fmt.Printf("os.ReadFile got %d bytes\n", len(data))

	return path, nil
}

func filepathJoinTemp(name string) string {
	return os.TempDir() + string(os.PathSeparator) + name
}

// === 7. Streaming large data: io.Copy between two files ===
//
// io.Copy never buffers the whole source in memory -- it loops, reading a
// small internal chunk (32KB by default) from src and writing it to dst,
// until src reports io.EOF. Copying a 50GB file costs ~32KB of memory, not
// 50GB.

func demoStreamingCopy(srcPath string) error {
	fmt.Println("--- 7. streaming a file copy with io.Copy ---")

	dstPath := filepathJoinTemp("go-labs-file-io-demo-copy.txt")

	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	n, err := io.Copy(dst, src)
	if err != nil {
		return err
	}
	fmt.Printf("streamed %d bytes from %s to %s\n", n, srcPath, dstPath)

	defer os.Remove(dstPath)
	return nil
}

// === 8. Manual chunked reads: process large data in fixed-size pieces ===
//
// When you need to DO something with each chunk (not just relay it), read
// into your own reusable buffer and loop until io.EOF. Memory use stays
// flat (== len(buf)) no matter how large the source is.

func demoChunkedReading() {
	fmt.Println("--- 8. manual chunked reads with a fixed buffer ---")

	r := strings.NewReader(strings.Repeat("go-bytes-", 50)) // simulate "large" input
	buf := make([]byte, 16)                                 // small on purpose, to show multiple iterations
	total := 0
	chunks := 0

	for {
		n, err := r.Read(buf)
		if n > 0 { // check n before err -- Read can return data AND io.EOF together
			total += n
			chunks++
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("read error:", err)
			return
		}
	}
	fmt.Printf("read %d bytes across %d chunks of <=%d bytes each\n", total, chunks, len(buf))
}

// === 9. bufio.Writer: batch many small writes into fewer syscalls ===
//
// Writing directly to an *os.File for every small piece of data means one
// syscall per Write. bufio.Writer buffers in memory and flushes in larger
// batches. Flush is mandatory -- unflushed data never reaches the file.

func demoBufferedWriter() (string, error) {
	fmt.Println("--- 9. bufio.Writer (buffered, must Flush) ---")

	path := filepathJoinTemp("go-labs-file-io-demo-buffered.txt")
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	for i := 1; i <= 5; i++ {
		fmt.Fprintf(w, "line %d\n", i) // buffered in memory so far, not on disk yet
	}
	if err := w.Flush(); err != nil { // without this, buffered lines would be lost
		return "", err
	}
	fmt.Println("flushed 5 buffered lines to", path)

	return path, nil
}

// === 10. bufio.Scanner: read a large file line by line ===
//
// Memory use is proportional to the LONGEST line, not the file size -- the
// key advantage over io.ReadAll + strings.Split for big line-oriented files
// (logs, CSVs).

func demoScanner(path string) error {
	fmt.Println("--- 10. bufio.Scanner: line-by-line reading ---")

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		fmt.Printf("  [%d] %s\n", lineNo, scanner.Text())
	}
	return scanner.Err() // Scan() absorbs io.EOF -- Err() reports real failures
}

// === 11. io.LimitReader: cap how much you'll ever read ===
//
// Turns an unbounded io.ReadAll(r) -- a memory-exhaustion risk on untrusted
// input -- into a bounded, safe one.

func demoLimitReader() {
	fmt.Println("--- 11. io.LimitReader ---")

	r := strings.NewReader(strings.Repeat("x", 1000))
	limited := io.LimitReader(r, 10) // read at most 10 bytes, then io.EOF

	data, _ := io.ReadAll(limited)
	fmt.Printf("read only %d of the original 1000 bytes: %q\n", len(data), string(data))
}

func main() {
	demoBytesAreBytes()
	fmt.Println()
	demoReaderWriter()
	fmt.Println()
	demoCopy()
	fmt.Println()
	demoFprint()
	fmt.Println()
	demoReadAll()
	fmt.Println()

	textPath, err := demoFileBasics()
	if err != nil {
		fmt.Println("file basics error:", err)
		return
	}
	defer os.Remove(textPath)
	fmt.Println()

	if err := demoStreamingCopy(textPath); err != nil {
		fmt.Println("streaming copy error:", err)
		return
	}
	fmt.Println()

	demoChunkedReading()
	fmt.Println()

	bufferedPath, err := demoBufferedWriter()
	if err != nil {
		fmt.Println("buffered writer error:", err)
		return
	}
	defer os.Remove(bufferedPath)
	fmt.Println()

	if err := demoScanner(bufferedPath); err != nil {
		fmt.Println("scanner error:", err)
		return
	}
	fmt.Println()

	demoLimitReader()
}
