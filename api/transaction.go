package api

import (
	"context"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v3/errors"
	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
)

// CreateTransaction validates a complete transaction and sends it through Sync
// using the positive ServerTimestamp from the last committed response. It keeps
// tx.ID unchanged and follows the client's write retry policy.
//
// A successful diff can contain conflicting changes. Before committing the full
// response and its cursor, check Transaction and Deletion for tx.ID and compare
// any returned version with the intended write. After an ambiguous failure,
// reconcile from the previous cursor before retrying with the same ID.
func (c *Client) CreateTransaction(ctx context.Context, serverTimestamp int64, tx models.Transaction) (models.Response, error) {
	if serverTimestamp <= 0 {
		return models.Response{}, errors.New(errors.ErrInvalidRequest, "serverTimestamp must be positive", nil)
	}
	if err := tx.ValidateForWrite(); err != nil {
		return models.Response{}, err
	}
	return c.Sync(ctx, models.Request{
		CurrentClientTimestamp: time.Now().Unix(),
		ServerTimestamp:        serverTimestamp,
		Transaction:            []models.Transaction{tx},
	})
}
