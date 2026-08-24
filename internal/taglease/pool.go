package taglease

import "errors"

type Pool struct { limit, active int }
type Lease struct { pool *Pool; closed bool }
func NewPool(limit int) *Pool { return &Pool{limit: limit} }
func (p *Pool) Acquire() (*Lease, error) {
	if p.active >= p.limit { return nil, errors.New("tag processing resources exhausted") }
	p.active++
	return &Lease{pool: p}, nil
}
func (l *Lease) Close() { if !l.closed { l.closed = true; l.pool.active-- } }
func (p *Pool) Active() int { return p.active }
