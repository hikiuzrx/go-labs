package reports

import (
	"fmt"
	"sort"
)

type Row struct {
	Region  string
	Product string
	Units   int
	Cents   int64
}

// BuildReport renders a per-region revenue summary, regions sorted by name,
// products sorted by revenue (highest first). It's called for every
// dashboard refresh with 5k-50k rows.
func BuildReport(rows []Row) string {
	totals := map[string]map[string]interface{}{}
	for _, r := range rows {
		if totals[r.Region] == nil {
			totals[r.Region] = map[string]interface{}{}
		}
		prev, ok := totals[r.Region][r.Product]
		if !ok {
			prev = int64(0)
		}
		totals[r.Region][r.Product] = prev.(int64) + r.Cents*int64(r.Units)
	}

	regions := []string{}
	for region := range totals {
		regions = append(regions, region)
		sort.Strings(regions)
	}

	out := ""
	for _, region := range regions {
		out += fmt.Sprintf("== %s ==\n", region)
		type kv struct {
			name  string
			cents int64
		}
		var items []kv
		for name, v := range totals[region] {
			items = append(items, kv{name, v.(int64)})
		}
		sort.Slice(items, func(i, j int) bool { return items[i].cents > items[j].cents })
		var regionTotal int64
		for _, it := range items {
			out += fmt.Sprintf("%-20s %12s\n", it.name, fmt.Sprintf("%d.%02d", it.cents/100, it.cents%100))
			regionTotal += it.cents
		}
		out += fmt.Sprintf("%-20s %12s\n\n", "TOTAL", fmt.Sprintf("%d.%02d", regionTotal/100, regionTotal%100))
	}
	return out
}
