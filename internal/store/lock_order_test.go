package store_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"testing"
	"time"

	"wera/internal/store"
	"wera/internal/testutil"
)

// Writers that share rows (two rankings embedding the same postings, every
// API process flushing request counts) take the rows' locks in the same
// order, so running them at once never deadlocks.
func TestConcurrentWritersDoNotDeadlock(t *testing.T) {
	pool := testutil.Pool(t)
	ctx := context.Background()
	t.Run("job embeddings", func(t *testing.T) {
		companyID, _ := testutil.Company(t, pool, "ai_ml")
		jobs := make([]testutil.Job, 300)
		for i := range jobs {
			jobs[i] = testutil.Job{Title: testutil.Unique("Engineer")}
		}
		ids := testutil.Jobs(t, pool, companyID, jobs...)
		model := testutil.Unique("embed")
		t.Cleanup(func() { pool.Exec(context.Background(), `DELETE FROM job_embeddings WHERE job_id = ANY($1)`, ids) })
		run(t, 6, 4, func(int) error {
			vecs := make(map[int64][]float32, len(ids))
			for _, id := range ids {
				vecs[id] = []float32{rand.Float32(), rand.Float32()}
			}
			return store.SaveJobEmbeddings(ctx, pool, model, vecs)
		})
	})
	t.Run("request counts", func(t *testing.T) {
		prefix := testutil.Unique("/api/lock-order")
		day := time.Now().UTC().Truncate(24 * time.Hour)
		t.Cleanup(func() {
			pool.Exec(context.Background(), `DELETE FROM api_requests_daily WHERE route LIKE $1 || '%'`, prefix)
		})
		run(t, 6, 4, func(int) error {
			counts := make([]store.RequestCount, 40)
			for i := range counts {
				counts[i] = store.RequestCount{Day: day, Route: fmt.Sprintf("%s/%d", prefix, i), Method: "GET", Requests: 1}
			}
			rand.Shuffle(len(counts), func(i, j int) { counts[i], counts[j] = counts[j], counts[i] })
			return store.AddRequestCounts(ctx, pool, counts)
		})
		var total int64
		if err := pool.QueryRow(ctx, `SELECT coalesce(sum(requests), 0) FROM api_requests_daily WHERE route LIKE $1 || '%'`, prefix).Scan(&total); err != nil {
			t.Fatal(err)
		}
		if want := int64(6 * 4 * 40); total != want {
			t.Errorf("counted %d requests; want %d", total, want)
		}
	})
}

// run calls write from workers goroutines, rounds times each, all at once.
func run(t *testing.T, workers, rounds int, write func(int) error) {
	t.Helper()
	var wg sync.WaitGroup
	errs := make(chan error, workers*rounds)
	for w := range workers {
		wg.Go(func() {
			for range rounds {
				if err := write(w); err != nil {
					errs <- err
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}
