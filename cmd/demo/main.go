package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go51/lease"
	"example.com/go51/manager"
)

func main() {
	v := lease.LeaseRecord{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := manager.Process(context.Background(), []lease.LeaseRecord{v}, func(got lease.LeaseRecord) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
