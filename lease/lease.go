package lease

import "time"

type Lease struct{ Until time.Time }

func (l *Lease) Renew(now time.Time, ttl time.Duration) {
	base := now
	if l.Until.After(base) {
		base = l.Until
	}
	l.Until = base.Add(ttl)
}
func (l Lease) Active(now time.Time) bool { return now.Before(l.Until) }
