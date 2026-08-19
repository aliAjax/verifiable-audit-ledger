//go:build integration

package postgres

import (
	"context"
	"fmt"
	"github.com/example/verifiable-audit-ledger/internal/auth"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/platform"
	"os"
	"sort"
	"sync"
	"testing"
	"time"
)

func integrationStore(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	s, e := Open(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Migrate(ctx, "../../../migrations"); e != nil {
		s.Close()
		t.Fatal(e)
	}
	t.Cleanup(s.Close)
	return s
}
func seed(t *testing.T, s *Store) (domain.Space, domain.APIKey, domain.Ledger) {
	t.Helper()
	now := time.Now().UTC()
	raw, digest, prefix, e := auth.GenerateKey()
	if e != nil {
		t.Fatal(e)
	}
	space := domain.Space{ID: platform.NewID("test_spc"), Name: "test", CreatedAt: now}
	key := domain.APIKey{ID: platform.NewID("test_key"), SpaceID: space.ID, Name: "test", Prefix: prefix, Digest: digest, CreatedAt: now}
	ledger := domain.Ledger{ID: platform.NewID("test_ldg"), SpaceID: space.ID, Name: "test", NextSequence: 1, CreatedAt: now}
	space, key, ledger, e = s.CreateSpace(context.Background(), space, key, ledger)
	if e != nil {
		t.Fatal(e)
	}
	if got, e := s.Authenticate(context.Background(), auth.Digest(raw)); e != nil || got.SpaceID != space.ID {
		t.Fatalf("authentication failed: %v", e)
	}
	return space, key, ledger
}
func TestConcurrentAppendUsesContinuousSequence(t *testing.T) {
	s := integrationStore(t)
	space, _, ledger := seed(t, s)
	const writers = 12
	sequences := make(chan int64, writers)
	failures := make(chan error, writers)
	var wg sync.WaitGroup
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			now := time.Now().UTC()
			events, e := s.Append(context.Background(), space.ID, ledger.ID, []domain.Event{{ID: platform.NewID("evt"), EventType: "parallel", Subject: fmt.Sprint(i), OccurredAt: now, ReceivedAt: now, Payload: []byte(`{"ok":true}`)}})
			if e != nil {
				failures <- e
				return
			}
			sequences <- events[0].Sequence
		}(i)
	}
	wg.Wait()
	close(sequences)
	close(failures)
	for e := range failures {
		t.Fatal(e)
	}
	all := make([]int, 0, writers)
	for n := range sequences {
		all = append(all, int(n))
	}
	sort.Ints(all)
	for i, n := range all {
		if n != i+1 {
			t.Fatalf("sequence gap: %v", all)
		}
	}
}
func TestEventsAreImmutableAndSpacesIsolated(t *testing.T) {
	s := integrationStore(t)
	space, _, ledger := seed(t, s)
	now := time.Now().UTC()
	items, e := s.Append(context.Background(), space.ID, ledger.ID, []domain.Event{{ID: platform.NewID("evt"), EventType: "created", Subject: "subject", OccurredAt: now, ReceivedAt: now, Payload: []byte(`{"x":1}`)}})
	if e != nil {
		t.Fatal(e)
	}
	other, _, _ := seed(t, s)
	if _, e = s.GetEvent(context.Background(), other.ID, ledger.ID, items[0].ID); e != domain.ErrNotFound {
		t.Fatalf("space isolation failed: %v", e)
	}
	if _, e = s.pool.Exec(context.Background(), "UPDATE events SET subject='changed' WHERE id=$1", items[0].ID); e == nil {
		t.Fatal("immutable event update succeeded")
	}
}
func TestBatchRollbackOnInvalidSecondRow(t *testing.T) {
	s := integrationStore(t)
	space, _, ledger := seed(t, s)
	now := time.Now().UTC()
	duplicate := platform.NewID("evt")
	_, e := s.Append(context.Background(), space.ID, ledger.ID, []domain.Event{{ID: duplicate, EventType: "one", Subject: "a", OccurredAt: now, ReceivedAt: now, Payload: []byte(`{}`)}, {ID: duplicate, EventType: "two", Subject: "b", OccurredAt: now, ReceivedAt: now, Payload: []byte(`{}`)}})
	if e == nil {
		t.Fatal("duplicate ID batch unexpectedly succeeded")
	}
	items, e := s.EventRange(context.Background(), ledger.ID, 1, 10)
	if e != nil {
		t.Fatal(e)
	}
	if len(items) != 0 {
		t.Fatalf("partial batch committed: %d", len(items))
	}
}
