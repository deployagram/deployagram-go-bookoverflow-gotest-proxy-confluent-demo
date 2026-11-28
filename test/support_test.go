package bookoverflow_test

import (
	"net/http"
	"net"
	"encoding/json"
	"io"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/deployagram/deployagram-go-bookoverflow-gotest-proxy-confluent-demo/bookoverflow"
	"github.com/deployagram/deployagram-go-bookoverflow-gotest-proxy-confluent-demo/internal/registry"
)

// topicBase is Deployagram's qualified name for the cross-org topic BookOverflow writes to.
const topicBase = "ORG_ctm_01m1j08sx96792d2tysabvyadp__COLON__SuppliedSuggestionsTopic"

// testClient calls BookOverflow from the test.
var testClient = http.DefaultClient

var refactoring = bookoverflow.BookSuggestion{
	Name:    "Refactoring",
	Edition: "1st",
	Format:  "paperback",
	Authors: []string{"Fowler Martin", "Beck Kent"},
}

var expectedSuggestion = bookoverflow.SuggestionMessage{
	Email:      "vitest@nodejs.com",
	Suggestion: refactoring,
}

// classicBooksDouble is a stand-in for ClassicBooks. It answers GET /ClassicBooks/random with one book. It listens on
// every interface, so the Proxy can reach it through host.docker.internal.
type classicBooksDouble struct {
	server *httptest.Server
	port   int
	mu     sync.Mutex
}

func startClassicBooksDouble(t *testing.T, book bookoverflow.BookSuggestion) *classicBooksDouble {
	t.Helper()
	listener, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	double := &classicBooksDouble{port: listener.Addr().(*net.TCPAddr).Port}
	double.server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/ClassicBooks/random" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(book)
	}))
	double.server.Listener.Close()
	double.server.Listener = listener
	double.server.Start()
	t.Cleanup(double.server.Close)
	return double
}

// URL is the double's address on this machine.
func (d *classicBooksDouble) URL() string {
	return d.server.URL
}

// Port is the double's port, which the Proxy uses.
func (d *classicBooksDouble) Port() int {
	return d.port
}

func schemaRegistry() *registry.Client {
	return registry.New(registryURL)
}

var _ = io.EOF
