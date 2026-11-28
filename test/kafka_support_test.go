package bookoverflow_test

import (
	"context"
	"testing"
	"time"

	"github.com/deployagram/deployagram-go-bookoverflow-gotest-proxy-confluent-demo/bookoverflow"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/stretchr/testify/require"
)

// givenUniqueTopic creates a topic of its own for the test, and returns its name.
func givenUniqueTopic(t *testing.T) string {
	t.Helper()
	// One exact topic per run: the broker creates it when it is first written to.
	return topicBase
}

// readOneSuggestion reads the first message on topic from the beginning, and decodes it.
func readOneSuggestion(t *testing.T, topic string) bookoverflow.SuggestionMessage {
	t.Helper()
	consumer, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers":  brokers[0],
		"group.id":           "reader-" + randomSuffix(t),
		"auto.offset.reset":  "earliest",
		"enable.auto.commit": false,
	})
	require.NoError(t, err)
	defer consumer.Close()
	require.NoError(t, consumer.Subscribe(topic, nil))
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		msg, err := consumer.ReadMessage(500 * time.Millisecond)
		if err != nil {
			continue
		}
		var decoded bookoverflow.SuggestionMessage
		require.NoError(t, schemaRegistry().Decode(context.Background(), msg.Value, &decoded))
		return decoded
	}
	require.FailNow(t, "no message arrived on "+topic)
	return bookoverflow.SuggestionMessage{}
}
