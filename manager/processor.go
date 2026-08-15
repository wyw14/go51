package manager

import (
	"context"
	"example.com/go51/lease"
)

func Process(ctx context.Context, values []lease.LeaseRecord, deliver func(lease.LeaseRecord) error) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		select { case <-ctx.Done(): return ctx.Err(); default: }
		if _, ok := seen[value.ID]; ok { continue }
		seen[value.ID] = struct{}{}
		if err := lease.Validate(value); err != nil { return err }
		if err := deliver(value.Clone()); err != nil { return err }
	}
	return nil
}
