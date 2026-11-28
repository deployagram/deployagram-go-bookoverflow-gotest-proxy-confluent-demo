package bookoverflow_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"

	"github.com/deployagram/deployagram-go/environment"
	"github.com/deployagram/deployagram-go/gotest"
	kafkastack "github.com/deployagram/deployagram-go/kafka-stack"
)

// brokers and registryURL point at the Kafka stack that the run started.
var (
	brokers     []string
	registryURL string
)

// TestMain starts the Collector and Proxy, then the Kafka broker and Schema Registry, and points the Collector at them.
func TestMain(m *testing.M) {
	os.Exit(gotest.MainWith(m, kafkastack.EnvironmentOptions(), startKafka))
}

// startKafka runs the Kafka stack's start-up for the run, then records where the broker and registry are.
func startKafka(ctx context.Context, env *environment.Environment) (func(), error) {
	stop, err := kafkastack.BeforeRun(ctx, env)
	if err != nil {
		return nil, err
	}
	brokers = []string{kafkastack.Current().Bootstrap}
	registryURL = kafkastack.Current().RegistryURL
	return stop, nil
}

// randomSuffix returns eight random hex characters, so each test's topic is its own.
func randomSuffix(t interface{ Fatal(...any) }) string {
	raw := make([]byte, 4)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(raw)
}
