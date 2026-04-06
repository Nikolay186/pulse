package messaging

const (
	TopicEvents = "events"
	TopicDLQ    = "events.dlq"
)

func AllTopics() []string {
	return []string{
		TopicEvents,
		TopicDLQ,
	}
}
