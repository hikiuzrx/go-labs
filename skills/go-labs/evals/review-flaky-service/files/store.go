package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

type Product struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Tags  []string `json:"tags"`
	Price int      `json:"price"`
}

type NotFoundError struct{ ID string }

func (e *NotFoundError) Error() string { return "product not found: " + e.ID }

type Store struct {
	cache  map[string]Product
	client *http.Client
	api    string
}

func NewStore(api string) *Store {
	return &Store{cache: map[string]Product{}, client: &http.Client{}, api: api}
}

// validate returns nil when the product is fine.
func validate(p Product) error {
	var err *NotFoundError
	if p.ID == "" {
		err = &NotFoundError{ID: "<empty>"}
	}
	return err
}

// Fetch loads a product from the upstream API and caches it.
func (s *Store) Fetch(id string) (Product, error) {
	if p, ok := s.cache[id]; ok {
		return p, nil
	}
	resp, err := s.client.Get(s.api + "/products/" + id)
	if err != nil {
		return Product{}, err
	}
	if resp.StatusCode == http.StatusNotFound {
		return Product{}, &NotFoundError{ID: id}
	}
	var p Product
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return Product{}, err
	}
	if err := validate(p); err != nil {
		return Product{}, err
	}
	s.cache[id] = p
	return p, nil
}

// FetchAll loads many products in parallel.
func (s *Store) FetchAll(ids []string) []Product {
	var wg sync.WaitGroup
	out := make([]Product, len(ids))
	for i, id := range ids {
		go func() {
			wg.Add(1)
			defer wg.Done()
			p, _ := s.Fetch(id)
			out[i] = p
		}()
	}
	wg.Wait()
	return out
}

// WithDefaultTags returns the product's tags plus the catalog defaults.
func WithDefaultTags(base []string) []string {
	return append(base, "catalog", "v2")
}

// FetchWithTimeout gives up after d.
func (s *Store) FetchWithTimeout(id string, d time.Duration) (Product, error) {
	result := make(chan Product)
	go func() {
		p, _ := s.Fetch(id)
		result <- p
	}()
	select {
	case p := <-result:
		return p, nil
	case <-time.After(d):
		return Product{}, errors.New("timeout")
	}
}

// ExportAll writes each product to its own JSON file.
func ExportAll(dir string, products []Product) error {
	for _, p := range products {
		f, err := os.Create(fmt.Sprintf("%s/%s.json", dir, p.ID))
		if err != nil {
			return err
		}
		defer f.Close()
		if err := json.NewEncoder(f).Encode(p); err != nil {
			return err
		}
	}
	return nil
}

var _ = io.EOF
