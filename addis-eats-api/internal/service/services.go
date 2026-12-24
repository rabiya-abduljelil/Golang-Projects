package service

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

type BoundedPool struct {
	jobs chan func()
	wg   sync.WaitGroup
}

func NewBoundedPool(workers, queueSize int) *BoundedPool {
	p := &BoundedPool{
		jobs: make(chan func(), queueSize),
	}
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for job := range p.jobs {
				job()
			}
		}()
	}
	return p
}

func (p *BoundedPool) Submit(fn func()) bool {
	select {
	case p.jobs <- fn:
		return true
	default:
		return false
	}
}

func (p *BoundedPool) Shutdown(ctx context.Context) error {
	close(p.jobs)
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func ClassifyComplaintText(text string) string {
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "late") || strings.Contains(lower, "slow") || strings.Contains(lower, "delay"):
		return "late_delivery"
	case strings.Contains(lower, "cold"):
		return "cold_food"
	case strings.Contains(lower, "missing") || strings.Contains(lower, "wrong"):
		return "missing_item"
	default:
		return "general_service"
	}
}

type OrderHub struct {
	mu   sync.RWMutex
	subs map[string]map[chan []byte]struct{}
}

func NewOrderHub() *OrderHub {
	return &OrderHub{
		subs: make(map[string]map[chan []byte]struct{}),
	}
}

func (h *OrderHub) Subscribe(orderID string) chan []byte {
	ch := make(chan []byte, 16)
	h.mu.Lock()
	if h.subs[orderID] == nil {
		h.subs[orderID] = make(map[chan []byte]struct{})
	}
	h.subs[orderID][ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *OrderHub) Unsubscribe(orderID string, ch chan []byte) {
	h.mu.Lock()
	if set, ok := h.subs[orderID]; ok {
		delete(set, ch)
		close(ch)
		if len(set) == 0 {
			delete(h.subs, orderID)
		}
	}
	h.mu.Unlock()
}

func (h *OrderHub) PublishOrderUpdate(orderID string, payload any) {
	msg, err := json.Marshal(map[string]any{
		"order_id":  orderID,
		"order":     payload,
		"timestamp": time.Now().UTC(),
	})
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for ch := range h.subs[orderID] {
		select {
		case ch <- msg:
		default:
		}
	}
}
