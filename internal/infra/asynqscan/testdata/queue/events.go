// Package queue is a fixture. The two halves never call each other; they agree on a string.
package queue

const (
	TypePayinReceived = "ledger:fund:received"
	TypePayoutFailed  = "ledger:payout:failed"
	// Enqueued by nobody: the producer was removed and the handler stayed.
	TypeLegacySweep = "ledger:legacy:sweep"
	// Handled by nobody, which means the work is created and silently dropped.
	TypeAuditTrail = "ledger:audit:trail"
)
