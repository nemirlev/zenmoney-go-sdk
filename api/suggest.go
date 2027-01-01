package api

import (
	"context"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
)

// Suggest requests merchant, payee, and tag suggestions for transaction. The
// full transaction is sent, including required zero values. Unset optional
// fields are omitted. Use SuggestPartial to send only selected hints.
func (c *Client) Suggest(ctx context.Context, transaction models.Transaction) (models.Transaction, error) {
	return c.internal.Suggest(ctx, transaction)
}

// SuggestBatch requests suggestions for multiple transactions in one API call.
// Use SuggestPartialBatch to send only selected fields. Results are returned
// in input order. A result count mismatch returns nil and an error with
// code ErrInvalidResponse.
func (c *Client) SuggestBatch(ctx context.Context, transactions []models.Transaction) ([]models.Transaction, error) {
	return c.internal.SuggestBatch(ctx, transactions)
}

// SuggestPartial requests suggestions using only the supplied fields.
func (c *Client) SuggestPartial(ctx context.Context, request models.SuggestRequest) (models.Transaction, error) {
	return c.internal.SuggestPartial(ctx, request)
}

// SuggestPartialBatch requests suggestions for partial transactions in input
// order. As with SuggestBatch, a result count mismatch returns ErrInvalidResponse.
func (c *Client) SuggestPartialBatch(ctx context.Context, requests []models.SuggestRequest) ([]models.Transaction, error) {
	return c.internal.SuggestPartialBatch(ctx, requests)
}
