package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	OutboxCounter = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "outbox_counter",
			Help: "Total number of RPCs started on the server.",
		}, []string{"topic"},
	)
)


func Register(r prometheus.Registerer) error {
    return r.Register(OutboxCounter)
}

func IncOutboxCounter(topic string) {
	OutboxCounter.With(prometheus.Labels{
		"topic": topic,
	}).Inc()

}

func DecOutboxCounter(topics []string) {
	for _, topic:=range topics {
		OutboxCounter.With(prometheus.Labels{
			"topic": topic,
		}).Dec()
	}
}
