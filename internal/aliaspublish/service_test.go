package aliaspublish

import (
	"reflect"
	"testing"
	"tagtopic/internal/aliasqueue"
)

func TestScheduledAliasesIgnoreCallerMutation(t *testing.T) {
	aliases := []string{"golang", "backend"}
	svc := New(&aliasqueue.Queue{})
	svc.Schedule(aliases)
	aliases[0], aliases[1] = "rust", "frontend"
	got := svc.Publish()
	if !reflect.DeepEqual(got, []string{"golang", "backend"}) {
		t.Fatalf("queued aliases changed after caller reuse and published aliases came from the next batch: got=%v", got)
	}
}
