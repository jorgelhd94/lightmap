// Package queue is a fixture. The two halves never call each other; they agree on a string.
package queue

const (
	TypePayinReceived = "revo:fund:received"
	TypePayoutFailed  = "revo:payout:failed"
	// Enqueued by nobody: the producer was removed and the handler stayed.
	TypeLegacySweep = "revo:legacy:sweep"
	// Handled by nobody, which means the work is created and silently dropped.
	TypeAuditTrail = "revo:audit:trail"
)
