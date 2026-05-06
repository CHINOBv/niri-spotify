// MockEventBusAdapter implements EventBusPort for testing
package adapters

type MockEventBusAdapter struct {
	subscribers map[string][]func(interface{})
}

func NewMockEventBusAdapter() *MockEventBusAdapter {
	return &MockEventBusAdapter{
		subscribers: make(map[string][]func(interface{})),
	}
}

func (m *MockEventBusAdapter) Publish(topic string, data interface{}) error {
	if subs, ok := m.subscribers[topic]; ok {
		for _, sub := range subs {
			go sub(data)
		}
	}
	return nil
}

func (m *MockEventBusAdapter) Subscribe(topic string, handler func(interface{})) func() {
	m.subscribers[topic] = append(m.subscribers[topic], handler)
	idx := len(m.subscribers[topic]) - 1
	return func() {
		if idx >= 0 && idx < len(m.subscribers[topic]) {
			m.subscribers[topic] = append(m.subscribers[topic][:idx], m.subscribers[topic][idx+1:]...)
		}
	}
}
