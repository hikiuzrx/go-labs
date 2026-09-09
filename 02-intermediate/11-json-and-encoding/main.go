package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// encoding/json builds directly on the Reader/Writer interfaces from chapter
// 10. Marshal/Unmarshal work on in-memory []byte, the same way io.ReadAll
// does; json.Encoder/Decoder work on any io.Writer/io.Reader, the same way
// io.Copy does -- including streaming large payloads without loading them
// all into memory at once.

// === Types used throughout ===

type Address struct {
	City string `json:"city"`
	Zip  string `json:"zip,omitempty"` // omitted from output when empty
}

type Person struct {
	Name     string   `json:"name"`
	Age      int      `json:"age"`
	Email    string   `json:"email,omitempty"` // omitted when ""
	Password string   `json:"-"`               // never marshaled, ever
	Address  Address  `json:"address"`
	Tags     []string `json:"tags,omitempty"` // omitted when nil/empty
}

// === 1. Marshal: Go value -> JSON bytes ===

func demoMarshal() {
	fmt.Println("--- 1. json.Marshal: Go value -> []byte ---")

	p := Person{
		Name:     "Ada",
		Age:      30,
		Password: "hunter2",
		Address:  Address{City: "London"}, // Zip left empty on purpose
	}

	data, err := json.Marshal(p)
	if err != nil {
		fmt.Println("marshal error:", err)
		return
	}
	fmt.Println(string(data))
	// Password is missing (json:"-"), zip and email are missing (omitempty
	// on empty values), tags is missing (omitempty on a nil slice) -- the
	// struct tags in the type definition drive all of this.
}

// === 2. Unmarshal: JSON bytes -> Go value ===

func demoUnmarshal() {
	fmt.Println("--- 2. json.Unmarshal: []byte -> Go value ---")

	raw := `{"name":"Grace","age":45,"address":{"city":"NYC","zip":"10001"}}`

	var p Person
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		fmt.Println("unmarshal error:", err)
		return
	}
	fmt.Printf("%+v\n", p)
}

// === 3. MarshalIndent: pretty-printed output ===

func demoIndent() {
	fmt.Println("--- 3. json.MarshalIndent ---")

	p := Person{Name: "Linus", Age: 55, Address: Address{City: "Helsinki", Zip: "00100"}, Tags: []string{"kernel", "git"}}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		fmt.Println("marshal error:", err)
		return
	}
	fmt.Println(string(data))
}

// === 4. Encoder/Decoder work on any Writer/Reader, not just []byte ===
//
// json.NewEncoder(w).Encode(v) and json.NewDecoder(r).Decode(&v) are the
// streaming counterparts to Marshal/Unmarshal -- exactly like fmt.Fprintf
// and io.ReadAll from chapter 10, they don't care whether w/r is a buffer,
// a file, or a network connection.

func demoEncoderDecoderOnBuffer() {
	fmt.Println("--- 4. json.Encoder/Decoder on a bytes.Buffer ---")

	var buf bytes.Buffer // implements both io.Writer and io.Reader

	enc := json.NewEncoder(&buf)
	enc.Encode(Person{Name: "Margaret", Age: 60}) // buf is a Writer here
	// Encode appends a trailing newline after each value -- useful for
	// writing a stream of JSON objects one per line (see section 6).

	dec := json.NewDecoder(&buf) // buf is a Reader here
	var p Person
	if err := dec.Decode(&p); err != nil {
		fmt.Println("decode error:", err)
		return
	}
	fmt.Printf("round-tripped: %+v\n", p)
}

// === 5. Encoding straight to a real file, decoding straight back ===
//
// *os.File implements io.Writer/io.Reader (chapter 10), so it plugs into
// json.NewEncoder/NewDecoder exactly like the buffer above.

func demoFileEncodeDecode() error {
	fmt.Println("--- 5. json.Encoder/Decoder on a real file ---")

	path := os.TempDir() + string(os.PathSeparator) + "go-labs-json-demo.json"

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(f).Encode(Person{Name: "Alan", Age: 41, Address: Address{City: "Cambridge"}}); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	defer os.Remove(path)

	rf, err := os.Open(path)
	if err != nil {
		return err
	}
	defer rf.Close()

	var p Person
	if err := json.NewDecoder(rf).Decode(&p); err != nil {
		return err
	}
	fmt.Printf("read back from disk: %+v\n", p)
	return nil
}

// === 6. Streaming a large JSON array without loading it all into memory ===
//
// Decoding straight into a []Person would allocate one slice sized to the
// WHOLE array -- the same problem io.ReadAll had for huge files in chapter
// 10. dec.Token()/dec.More() let you consume one array element at a time.

func demoStreamingArray() error {
	fmt.Println("--- 6. streaming a JSON array element by element ---")

	// Simulate a "large" JSON array as an in-memory reader.
	src := `[{"name":"a","age":1},{"name":"b","age":2},{"name":"c","age":3}]`
	dec := json.NewDecoder(bytes.NewReader([]byte(src)))

	if _, err := dec.Token(); err != nil { // consume the opening '['
		return err
	}

	count := 0
	for dec.More() { // true as long as another array element is coming
		var p Person
		if err := dec.Decode(&p); err != nil {
			return err
		}
		count++
		fmt.Printf("  processed element %d: %s (age %d)\n", count, p.Name, p.Age)
	}

	if _, err := dec.Token(); err != nil { // consume the closing ']'
		return err
	}
	fmt.Printf("streamed %d elements, never held them all in one slice\n", count)
	return nil
}

// === 7. Dynamic/unknown JSON shapes ===

func demoDynamicJSON() {
	fmt.Println("--- 7. dynamic JSON: map[string]interface{} and json.RawMessage ---")

	// 7a. No fixed schema at all: decode into a map. Every JSON number
	// becomes a Go float64, even if it looks like an integer -- a common
	// gotcha.
	raw := `{"type":"circle","radius":5}`
	var generic map[string]interface{}
	json.Unmarshal([]byte(raw), &generic)
	radius := generic["radius"].(float64) // must assert the concrete type
	fmt.Printf("generic map: type=%v radius=%v (Go type: %T)\n", generic["type"], radius, radius)

	// 7b. Known envelope, unknown payload: defer parsing the "data" field
	// until the "type" discriminator tells you what shape to expect.
	type Event struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"` // kept as raw bytes for now
	}
	eventRaw := `{"type":"person","data":{"name":"Zoe","age":22}}`

	var ev Event
	json.Unmarshal([]byte(eventRaw), &ev)

	switch ev.Type {
	case "person":
		var p Person
		json.Unmarshal(ev.Data, &p) // parse Data only now that we know its shape
		fmt.Printf("event payload: %+v\n", p)
	default:
		fmt.Println("unknown event type:", ev.Type)
	}
}

// === 8. Custom MarshalJSON/UnmarshalJSON ===
//
// Implement these two methods to take full control of how a type is
// represented in JSON -- here, an int-backed enum reads/writes as a string.

type Status int

const (
	StatusActive Status = iota
	StatusInactive
)

func (s Status) String() string {
	if s == StatusActive {
		return "active"
	}
	return "inactive"
}

func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String()) // encode as a JSON string, not a number
}

func (s *Status) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	switch str {
	case "active":
		*s = StatusActive
	case "inactive":
		*s = StatusInactive
	default:
		return fmt.Errorf("unknown status %q", str)
	}
	return nil
}

func demoCustomMarshaling() {
	fmt.Println("--- 8. custom MarshalJSON/UnmarshalJSON ---")

	data, _ := json.Marshal(StatusActive)
	fmt.Println("marshaled:", string(data)) // "active", not 0

	var s Status
	json.Unmarshal([]byte(`"inactive"`), &s)
	fmt.Printf("unmarshaled: %v (underlying int: %d)\n", s, s)
}

// === 9. Error handling: JSON errors are typed ===

func demoErrorHandling() {
	fmt.Println("--- 9. typed JSON errors ---")

	// Malformed JSON -> *json.SyntaxError
	var v interface{}
	err := json.Unmarshal([]byte(`{"broken":`), &v)
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		fmt.Printf("syntax error at byte offset %d: %v\n", syntaxErr.Offset, syntaxErr)
	}

	// Well-formed JSON, wrong Go type -> *json.UnmarshalTypeError
	var p Person
	err = json.Unmarshal([]byte(`{"age":"not-a-number"}`), &p)
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		fmt.Printf("type error: field %q expected %v, got %v\n", typeErr.Field, typeErr.Type, typeErr.Value)
	}
}

func main() {
	demoMarshal()
	fmt.Println()
	demoUnmarshal()
	fmt.Println()
	demoIndent()
	fmt.Println()
	demoEncoderDecoderOnBuffer()
	fmt.Println()

	if err := demoFileEncodeDecode(); err != nil {
		fmt.Println("file encode/decode error:", err)
		return
	}
	fmt.Println()

	if err := demoStreamingArray(); err != nil {
		fmt.Println("streaming array error:", err)
		return
	}
	fmt.Println()

	demoDynamicJSON()
	fmt.Println()

	demoCustomMarshaling()
	fmt.Println()

	demoErrorHandling()
}
