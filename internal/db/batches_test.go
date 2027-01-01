// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"context"
	"sort"
	"testing"
)

// TestListBatchesPagesByCompositeCursor walks pages with the id cursor and
// expects every batch exactly once, newest first, including same-second ties.
func TestListBatchesPagesByCompositeCursor(t *testing.T) {
	cases := []struct {
		name      string
		createdAt func(int) int64
	}{
		{"distinct timestamps", func(i int) int64 { return int64(i * 10) }},
		{"equal timestamps", func(int) int64 { return 100 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := retentionTestRepo(t)
			ctx := context.Background()

			type row struct {
				id        string
				createdAt int64
			}
			rows := make([]row, 0, 5)
			for i := range 5 {
				batch, err := repo.CreateBatch(ctx, "file", "/v1/chat/completions", "24h", nil, "key-a")
				if err != nil {
					t.Fatalf("CreateBatch %d: %v", i, err)
				}
				createdAt := tc.createdAt(i)
				if _, err := repo.db.ExecContext(ctx, `UPDATE batches SET created_at = ? WHERE id = ?`, createdAt, batch.ID); err != nil {
					t.Fatalf("set created_at %d: %v", i, err)
				}
				rows = append(rows, row{id: batch.ID, createdAt: createdAt})
			}

			var got []string
			cursor := ""
			for range 5 {
				page, err := repo.ListBatches(ctx, BatchFilter{Limit: 2, After: cursor, APIKeyID: "key-a"})
				if err != nil {
					t.Fatalf("ListBatches after %q: %v", cursor, err)
				}
				if len(page) == 0 {
					break
				}
				for _, batch := range page {
					got = append(got, batch.ID)
				}
				cursor = page[len(page)-1].ID
			}

			sort.Slice(rows, func(i, j int) bool {
				if rows[i].createdAt != rows[j].createdAt {
					return rows[i].createdAt > rows[j].createdAt
				}
				return rows[i].id > rows[j].id
			})
			want := make([]string, len(rows))
			for i, r := range rows {
				want[i] = r.id
			}
			if len(got) != len(want) {
				t.Fatalf("paged ids = %v, want %v", got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("paged ids = %v, want %v", got, want)
				}
			}
		})
	}
}

// TestListBatchesClampsThePageSize pins the upper bound on a page: the limit
// comes from a query parameter, and one request must not materialise the whole
// batches table in memory.
func TestListBatchesClampsThePageSize(t *testing.T) {
	repo := retentionTestRepo(t)
	ctx := context.Background()
	for i := range 150 {
		if _, err := repo.CreateBatch(ctx, "file", "/v1/chat/completions", "24h", nil, "key-a"); err != nil {
			t.Fatalf("CreateBatch %d: %v", i, err)
		}
	}

	batches, err := repo.ListBatches(ctx, BatchFilter{Limit: 1 << 30, APIKeyID: "key-a"})
	if err != nil {
		t.Fatalf("ListBatches: %v", err)
	}
	if len(batches) > 100 {
		t.Fatalf("ListBatches returned %d rows for an unbounded limit; the page size must be clamped", len(batches))
	}
	if len(batches) == 0 {
		t.Fatal("ListBatches returned no rows")
	}
}
