package runner

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestReport(t *testing.T) {
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	entries := []Entry{
		{Time: t0, Item: "T-2", Step: "plan", Attempt: 1, Outcome: "advanced", CostUSD: 1, Seconds: 60},
		{Time: t0.Add(time.Hour), Item: "T-2", Step: "ship", Attempt: 1, Outcome: "retry", CostUSD: 1, Seconds: 60},
		{Time: t0.Add(2 * time.Hour), Item: "T-2", Step: "ship", Attempt: 2, Outcome: "advanced", CostUSD: 1, Seconds: 90},
		{Time: t0, Item: "T-1", Step: "build", Attempt: 1, Outcome: "stuck", CostUSD: 2, Seconds: 30},
		{Time: t0.Add(-time.Minute), Item: "BUG-9", Step: "build", Attempt: 1, Outcome: "advanced", CostUSD: 0.5, Seconds: 10},
	}

	t.Run("a partial or empty line is skipped and counted, blank lines are ignored", func(t *testing.T) {
		var b strings.Builder
		for _, e := range entries[:2] {
			j, _ := json.Marshal(e)
			b.Write(append(j, '\n'))
		}
		b.WriteString("\n   \nnull\n{\"time\":\"2026-11-01T10:00:00Z\",\"ite")
		got, skipped, err := ReadLog(strings.NewReader(b.String()))
		if err != nil || skipped != 2 || len(got) != 2 || got[1].Step != "ship" {
			t.Errorf("ReadLog: %d entries, %d skipped, %v; want 2 entries, 2 skipped", len(got), skipped, err)
		}
	})

	t.Run("rows are ordered by first session, ties by id, whatever the line order", func(t *testing.T) {
		want := Report(entries)
		ids := []string{}
		for _, r := range want {
			ids = append(ids, r.Item)
		}
		if strings.Join(ids, " ") != "BUG-9 T-1 T-2" {
			t.Fatalf("order %v, want BUG-9 T-1 T-2", ids)
		}
		shuffled := []Entry{entries[2], entries[4], entries[0], entries[3], entries[1]}
		if got := Report(shuffled); !reflect.DeepEqual(got, want) {
			t.Errorf("shuffled lines fold to\n%+v\nwant\n%+v", got, want)
		}
	})

	t.Run("cycle ends at the end of the last ship that advanced; an unshipped item has none", func(t *testing.T) {
		rows := Report(entries)
		t2 := rows[2]
		if t2.Steps != 2 || t2.First != 1 || t2.Retries != 1 || t2.CostUSD != 3 || t2.Seconds != 210 {
			t.Errorf("T-2 row %+v", t2)
		}
		end := t0.Add(2*time.Hour + 90*time.Second)
		if t2.Shipped == nil || !t2.Shipped.Equal(end) || t2.CycleSeconds == nil || *t2.CycleSeconds != end.Sub(t0).Seconds() {
			t.Errorf("T-2 shipped %v, cycle %v; want %v, %v", t2.Shipped, t2.CycleSeconds, end, end.Sub(t0).Seconds())
		}
		if t1 := rows[1]; t1.Shipped != nil || t1.CycleSeconds != nil || t1.First != 0 {
			t.Errorf("T-1 never shipped, but its row is %+v", t1)
		}
	})

	t.Run("totals sum the rows", func(t *testing.T) {
		tot := Totals(Report(entries))
		if tot.Item != "total" || tot.Steps != 4 || tot.First != 2 || tot.Retries != 1 || tot.CostUSD != 5.5 || tot.Seconds != 250 || tot.CycleSeconds != nil {
			t.Errorf("totals %+v", tot)
		}
		if tot := Totals(nil); tot.Item != "total" || tot.Steps != 0 {
			t.Errorf("totals of nothing %+v", tot)
		}
	})
}
