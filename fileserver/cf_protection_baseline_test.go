package main

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/haiwen/seafile-server/fileserver/diff"
)

// Measure SQL round trips, not database latency. Each transaction covers one
// batch under the same parent, matching the large flat directory workload.
func TestProtectionFlatDirectorySQLBudget(t *testing.T) {
	for _, total := range []int{100, 1000, 9000} {
		for _, batch := range []int{1, 100} {
			t.Run(fmt.Sprintf("files=%d/batch=%d", total, batch), func(t *testing.T) {
				queries, commits := 0, 0
				for start := 0; start < total; start += batch {
					f := &uploadGuardFixture{}
					changes := make([]*diff.DiffEntry, batch)
					for i := range changes {
						changes[i] = &diff.DiffEntry{Name: fmt.Sprintf("design/%d.txt", start+i)}
					}
					withProtectionFixture(t, f, func(tx *sql.Tx) {
						if err := cfProtectionChanges(context.Background(), tx, "repo", changes); err != nil {
							t.Fatal(err)
						}
					})
					queries += len(f.queries)
					commits++
				}
				t.Logf("simulated transactions=%d protection queries=%d", commits, queries)
				if queries == 0 || queries > 2*total+commits {
					t.Fatalf("unexpected SQL count %d", queries)
				}
			})
		}
	}
}
