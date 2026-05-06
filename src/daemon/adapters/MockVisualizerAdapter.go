// MockVisualizerAdapter implements VisualizerDataPort for testing
package adapters

import (
	"math"
	"time"
)

type MockVisualizerAdapter struct {
	subscribers []func([]float64)
	stopChan    chan bool
}

func NewMockVisualizerAdapter() *MockVisualizerAdapter {
	adapter := &MockVisualizerAdapter{
		stopChan: make(chan bool),
	}
	go adapter.startAnimation()
	return adapter
}

func (m *MockVisualizerAdapter) SubscribeBars(handler func([]float64)) func() {
	m.subscribers = append(m.subscribers, handler)
	idx := len(m.subscribers) - 1
	return func() {
		if idx >= 0 && idx < len(m.subscribers) {
			m.subscribers = append(m.subscribers[:idx], m.subscribers[idx+1:]...)
		}
	}
}

func (m *MockVisualizerAdapter) startAnimation() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	phase := 0.0
	for {
		select {
		case <-ticker.C:
			// Generate synthetic spectrum bars (sine wave pattern)
			bars := make([]float64, 16)
			for i := range bars {
				bars[i] = 0.1 + 0.9*math.Abs(math.Sin(phase+float64(i)*0.2))
			}
			phase += 0.1

			// Send to all subscribers
			for _, sub := range m.subscribers {
				go sub(bars)
			}
		case <-m.stopChan:
			return
		}
	}
}

func (m *MockVisualizerAdapter) Stop() {
	close(m.stopChan)
}
