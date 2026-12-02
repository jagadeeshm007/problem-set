package obs

import "io"

// Registry holds metrics and renders them in the Prometheus text exposition format (v0.0.4).
// Safe for concurrent use.
//
// Output rules (the tests compare exact text):
//   - metrics sorted by name; each starts with "# HELP <name> <help>" then "# TYPE <name> <type>"
//   - series of a metric sorted by their label values (in label-name declaration order)
//   - labels rendered as {a="x",b="y"} in declaration order; values escape \ " and newline as \\ \" \n
//   - numbers formatted with strconv.FormatFloat(v, 'g', -1, 64); +Inf renders as "+Inf"
//   - histograms: cumulative "<name>_bucket{le="..."}" lines for each bucket plus le="+Inf",
//     then "<name>_sum" and "<name>_count"
//   - a blank line is NOT printed between metrics
type Registry struct {
	// TODO: your fields
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	// TODO: implement
	return &Registry{}
}

// Counter registers a counter with optional label names. Registering the same name twice panics.
func (r *Registry) Counter(name, help string, labels ...string) *Counter {
	// TODO: implement
	return &Counter{}
}

// Gauge registers a gauge (no labels).
func (r *Registry) Gauge(name, help string) *Gauge {
	// TODO: implement
	return &Gauge{}
}

// Histogram registers a histogram (no labels) with ascending upper bounds.
func (r *Registry) Histogram(name, help string, buckets []float64) *Histogram {
	// TODO: implement
	return &Histogram{}
}

// WriteText writes every metric.
func (r *Registry) WriteText(w io.Writer) error {
	// TODO: implement
	return nil
}

// Counter only goes up.
type Counter struct {
	// TODO: your fields
}

// Inc adds 1 to the series with these label values (must match the declared label count, else panic).
func (c *Counter) Inc(labelValues ...string) { c.Add(1, labelValues...) }

// Add adds v (must be >= 0, else panic).
func (c *Counter) Add(v float64, labelValues ...string) {
	// TODO: implement
}

// Gauge goes up and down.
type Gauge struct {
	// TODO: your fields
}

// Set sets the value.
func (g *Gauge) Set(v float64) {
	// TODO: implement
}

// Histogram counts observations into buckets.
type Histogram struct {
	// TODO: your fields
}

// Observe records one value.
func (h *Histogram) Observe(v float64) {
	// TODO: implement
}
