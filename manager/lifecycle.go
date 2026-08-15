package manager

import (
	"time"
	"example.com/go51/registry"
)

func Expire(store *registry.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
