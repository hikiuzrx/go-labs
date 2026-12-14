package reports

import (
	"fmt"
	"strings"
	"testing"
)

func sampleRows(n int) []Row {
	regions := []string{"emea", "apac", "amer", "latam"}
	rows := make([]Row, n)
	for i := range rows {
		rows[i] = Row{
			Region:  regions[i%len(regions)],
			Product: fmt.Sprintf("sku-%03d", i%250),
			Units:   1 + i%7,
			Cents:   int64(199 + i%5000),
		}
	}
	return rows
}

func TestBuildReport(t *testing.T) {
	out := BuildReport([]Row{
		{"emea", "b", 2, 150},
		{"emea", "a", 1, 1000},
		{"apac", "c", 3, 5},
	})
	want := "== apac ==\n" +
		"c                            0.15\n" +
		"TOTAL                        0.15\n\n" +
		"== emea ==\n" +
		"a                           10.00\n" +
		"b                            3.00\n" +
		"TOTAL                       13.00\n\n"
	if out != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
	if !strings.Contains(BuildReport(sampleRows(1000)), "TOTAL") {
		t.Fatal("missing totals")
	}
}
