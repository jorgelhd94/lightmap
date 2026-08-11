package queue

import "github.com/hibiken/asynq"

type Processor struct{}

func (Processor) HandlePayinReceived(payload []byte) error { return nil }
func (Processor) HandlePayoutFailed(payload []byte) error  { return nil }
func (Processor) HandleLegacySweep(payload []byte) error   { return nil }

func Register(mux *asynq.ServeMux, p Processor) {
	mux.HandleFunc(TypePayinReceived, p.HandlePayinReceived)
	mux.HandleFunc(TypePayoutFailed, p.HandlePayoutFailed)
	mux.HandleFunc(TypeLegacySweep, p.HandleLegacySweep)
}
