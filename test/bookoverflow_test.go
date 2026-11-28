package bookoverflow_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/deployagram/deployagram-go-bookoverflow-gotest-proxy-confluent-demo/bookoverflow"
	"github.com/deployagram/deployagram-go/core"
	"github.com/deployagram/deployagram-go/gotest"
	kafkaconfluent "github.com/deployagram/deployagram-go/kafka-confluent"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/stretchr/testify/require"
)

func TestBookOverflow(t *testing.T) {
	t.Run("suggestionIsPublished", func(t *testing.T) {
		classicBooks := startClassicBooksDouble(t, refactoring)
		gotest.Setup(t, gotest.Config{Name: "BookOverflowTest", ProxyConfig: core.Route("BookOverflow", "ClassicBooks", "ClassicBooks/random", fmt.Sprintf("http://host.docker.internal:%d/ClassicBooks/random", classicBooks.Port()))})
		topic := givenUniqueTopic(t)
		server := givenBookOverflowIsRunning(t, topic, gotest.Environment().ProxyURL)

		response := whenSuggestionIsRequested(t, viaProxy(server), "vitest@nodejs.com")

		thenResponseIsTheBook(t, response, refactoring)
		thenSuggestionIsOnKafka(t, topic, expectedSuggestion)
	})

	t.Run("rejectsARequestWithoutAnEmail", func(t *testing.T) {
		classicBooks := startClassicBooksDouble(t, refactoring)
		gotest.Setup(t, gotest.Config{Name: "BookOverflowTest", ProxyConfig: core.Route("BookOverflow", "ClassicBooks", "ClassicBooks/random", fmt.Sprintf("http://host.docker.internal:%d/ClassicBooks/random", classicBooks.Port()))})
		server := givenBookOverflowIsRunning(t, givenUniqueTopic(t), gotest.Environment().ProxyURL)

		response := whenSuggestionIsRequested(t, viaProxy(server), "")

		require.Equal(t, http.StatusBadRequest, response.StatusCode)
	})
}

func givenBookOverflowIsRunning(t *testing.T, topic, classicBooksURL string) *httptest.Server {
	t.Helper()
	app, err := bookoverflow.New(bookoverflow.Config{
		Brokers:         brokers,
		Topic:           topic,
		Registry:        schemaRegistry(),
		ClassicBooksURL: classicBooksURL,
		WrapProducer: func(p *kafka.Producer) bookoverflow.MessageProducer {
			return kafkaconfluent.NewProducer(p, gotest.Environment().Logger, "BookOverflow")
		},
	})
	require.NoError(t, err)
	t.Cleanup(app.Close)
	server := serveOnAllInterfaces(app.Handler())
	t.Cleanup(server.Close)
	return server
}

func whenSuggestionIsRequested(t *testing.T, baseURL, email string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, baseURL+"/BookOverflow/suggestion?email="+email, nil)
	require.NoError(t, err)
	resp, err := testClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func thenResponseIsTheBook(t *testing.T, response *http.Response, expected bookoverflow.BookSuggestion) {
	t.Helper()
	require.Equal(t, http.StatusOK, response.StatusCode)
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	var book bookoverflow.BookSuggestion
	require.NoError(t, json.Unmarshal(body, &book))
	require.Equal(t, expected, book)
}

func thenSuggestionIsOnKafka(t *testing.T, topic string, expected bookoverflow.SuggestionMessage) {
	t.Helper()
	require.Equal(t, expected, readOneSuggestion(t, topic))
}

var _ = fmt.Sprint
