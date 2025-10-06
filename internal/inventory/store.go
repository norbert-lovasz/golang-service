package inventory

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type ReservationStatus string

const (
	StatusReserved  ReservationStatus = "reserved"
	StatusAllocated ReservationStatus = "allocated"
	StatusReleased  ReservationStatus = "released"
	StatusExpired   ReservationStatus = "expired"
)

type Reservation struct {
	ID        string            `json:"reservationId"`
	SKU       string            `json:"sku"`
	Qty       int               `json:"qty"`
	ExpiresAt time.Time         `json:"expiresAt"`
	Status    ReservationStatus `json:"status"`
}

type stockCounters struct {
	stock     int // total stock for the SKU
	reserved  int // sum of active reservations
	allocated int // sum of allocations
}

type Store struct {
	mu           sync.Mutex
	defaultStock int
	bySKU        map[string]*stockCounters
	res          map[string]*Reservation
}

type Option func(*Store)

func WithDefaultStock(n int) Option {
	return func(s *Store) { s.defaultStock = n }
}

func NewStore(opts ...Option) *Store {
	s := &Store{
		defaultStock: 1000,
		bySKU:        make(map[string]*stockCounters),
		res:          make(map[string]*Reservation),
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

func (s *Store) ensureSKU(sku string) *stockCounters {
	if c, ok := s.bySKU[sku]; ok {
		return c
	}
	c := &stockCounters{stock: s.defaultStock}
	s.bySKU[sku] = c
	return c
}

var (
	ErrInsufficient = errors.New("insufficient available stock")
	ErrNotFound     = errors.New("reservation not found")
	ErrBadState     = errors.New("invalid reservation state")
)

func (s *Store) Reserve(sku string, qty int, ttl time.Duration) (*Reservation, error) {
	if qty <= 0 {
		return nil, errors.New("qty must be > 0")
	}
	if ttl <= 0 {
		return nil, errors.New("ttl must be > 0")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	c := s.ensureSKU(sku)
	available := c.stock - c.reserved - c.allocated
	if available < qty {
		return nil, ErrInsufficient
	}

	id := uuid.NewString()
	r := &Reservation{
		ID:        id,
		SKU:       sku,
		Qty:       qty,
		ExpiresAt: time.Now().Add(ttl),
		Status:    StatusReserved,
	}
	c.reserved += qty
	s.res[id] = r

	// TTL expiry
	time.AfterFunc(ttl, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		cur, ok := s.res[id]
		if !ok {
			return
		}
		if cur.Status == StatusReserved {
			cur.Status = StatusExpired
			cc := s.ensureSKU(cur.SKU)
			cc.reserved -= cur.Qty
			if cc.reserved < 0 {
				cc.reserved = 0
			}
		}
	})

	return r, nil
}

func (s *Store) Allocate(reservationID string) (*Reservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, ok := s.res[reservationID]
	if !ok {
		return nil, ErrNotFound
	}
	if r.Status != StatusReserved {
		return nil, ErrBadState
	}
	if time.Now().After(r.ExpiresAt) {
		r.Status = StatusExpired
		cc := s.ensureSKU(r.SKU)
		if cc.reserved >= r.Qty {
			cc.reserved -= r.Qty
		}
		return nil, ErrBadState
	}

	cc := s.ensureSKU(r.SKU)
	if cc.reserved < r.Qty {
		return nil, ErrBadState
	}
	cc.reserved -= r.Qty
	cc.allocated += r.Qty
	r.Status = StatusAllocated
	return r, nil
}

func (s *Store) Release(reservationID string) (*Reservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, ok := s.res[reservationID]
	if !ok {
		return nil, ErrNotFound
	}
	switch r.Status {
	case StatusReserved:
		cc := s.ensureSKU(r.SKU)
		if cc.reserved >= r.Qty {
			cc.reserved -= r.Qty
		}
		r.Status = StatusReleased
	case StatusAllocated:
		// If already allocated, we don't modify counters here (would be a return)
		return nil, ErrBadState
	case StatusExpired, StatusReleased:
		return nil, ErrBadState
	}
	return r, nil
}

type Stock struct {
	SKU       string `json:"sku"`
	Available int    `json:"available"`
	Reserved  int    `json:"reserved"`
	Allocated int    `json:"allocated"`
}

func (s *Store) GetStock(sku string) Stock {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.ensureSKU(sku)
	return Stock{
		SKU:       sku,
		Available: c.stock - c.reserved - c.allocated,
		Reserved:  c.reserved,
		Allocated: c.allocated,
	}
}
