package api

import (
	"context"

	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
)

// Suggest requests merchant, payee, and tag suggestions for transaction. The
// transaction may be partially populated; for example, it may contain only a
// payee. The returned transaction contains the values suggested by ZenMoney.
func (c *Client) Suggest(ctx context.Context, transaction models.Transaction) (models.Transaction, error) {
	return c.internal.Suggest(ctx, transaction)
}

// SuggestBatch requests suggestions for multiple transactions in one API call.
// Each transaction may be partially populated. Results are returned in input
// order. If the result count differs from the input count, SuggestBatch returns
// nil and an error with code ErrInvalidResponse.
func (c *Client) SuggestBatch(ctx context.Context, transactions []models.Transaction) ([]models.Transaction, error) {
	return c.internal.SuggestBatch(ctx, transactions)
}
