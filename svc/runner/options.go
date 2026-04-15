package runner

import (
	"time"

	restate "github.com/restatedev/sdk-go"
)

var Opts = []restate.ServiceDefinitionOption{
	restate.WithInvocationRetryPolicy(
		restate.WithMaxAttempts(10),
		restate.WithMaxInterval(24*time.Hour),
		restate.PauseOnMaxAttempts(),
		restate.WithInitialInterval(5*time.Second),
	),
	restate.WithInactivityTimeout(15 * time.Minute),
	restate.WithAbortTimeout(15 * time.Minute),
	restate.WithIdempotencyRetention(60 * time.Minute),
	restate.WithJournalRetention(7 * 24 * time.Hour),
	restate.WithIngressPrivate(false),
	restate.WithEnableLazyState(true),
}
