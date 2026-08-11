package queue

import "github.com/hibiken/asynq"

type Client struct{ inner *asynq.Client }

func (c *Client) EnqueuePayinReceived(payload []byte) error {
	task := asynq.NewTask(TypePayinReceived, payload)
	_, err := c.inner.Enqueue(task)
	return err
}

func (c *Client) EnqueuePayoutFailed(payload []byte) error {
	_, err := c.inner.Enqueue(asynq.NewTask(TypePayoutFailed, payload))
	return err
}

// The same work created from a second place, which is what makes a payin fan out.
func (c *Client) RetryPayinReceived(payload []byte) error {
	_, err := c.inner.Enqueue(asynq.NewTask(TypePayinReceived, payload))
	return err
}

func (c *Client) EnqueueAudit(payload []byte) error {
	_, err := c.inner.Enqueue(asynq.NewTask(TypeAuditTrail, payload))
	return err
}
