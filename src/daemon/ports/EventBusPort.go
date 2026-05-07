// EventBusPort defines event bus operations
package ports

type EventBusPort interface {
	Publish(topic string, data interface{}) error
	Subscribe(topic string, handler func(interface{})) func()
}
