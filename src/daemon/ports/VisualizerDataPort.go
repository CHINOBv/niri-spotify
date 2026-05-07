// VisualizerDataPort defines visualizer data operations
package ports

type VisualizerDataPort interface {
	SubscribeBars(handler func([]float64)) func()
}
