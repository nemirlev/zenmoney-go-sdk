package client

import (
	"context"
	"encoding/json"
	stdErrors "errors"
	"io"
	"net/http"

	"github.com/nemirlev/zenmoney-go-sdk/v3/errors"
	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
)

// SyncTransactions delivers rows during decoding. Only return the rest of the
// diff once the entire operation, including closing the body, has succeeded.
func (c *Client) SyncTransactions(ctx context.Context, body models.Request, consume func(context.Context, models.Transaction) error) (models.Response, error) {
	if consume == nil {
		return models.Response{}, errors.New(errors.ErrInvalidRequest, "transaction consumer is nil", nil)
	}
	var result models.Response
	err := c.doRequest(ctx, "diff/", body, func(ctx context.Context, resp *http.Response, reader io.Reader) error {
		var consumerErr error
		err := decodeDiff(json.NewDecoder(reader), &result, func(tx models.Transaction) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			consumerErr = consume(ctx, tx)
			if consumerErr != nil {
				return consumerErr
			}
			return ctx.Err()
		})
		if consumerErr != nil {
			return consumerErr
		}
		if ctx.Err() != nil {
			return errors.New(errors.ErrNetworkError, "request context ended", ctx.Err())
		}
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		if err != nil {
			return invalidResponse(resp, "failed to decode sync response", err)
		}
		return nil
	})
	if err != nil {
		return models.Response{}, err
	}
	return result, nil
}

func decodeDiff(dec *json.Decoder, result *models.Response, consume func(models.Transaction) error) error {
	if err := expectDelimiter(dec, '{'); err != nil {
		return err
	}
	var timestamp *int64
	fields := map[string]any{
		"serverTimestamp": &timestamp,
		"instrument":      &result.Instrument,
		"country":         &result.Country,
		"company":         &result.Company,
		"user":            &result.User,
		"account":         &result.Account,
		"tag":             &result.Tag,
		"merchant":        &result.Merchant,
		"budget":          &result.Budget,
		"reminder":        &result.Reminder,
		"reminderMarker":  &result.ReminderMarker,
		"deletion":        &result.Deletion,
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		name, ok := key.(string)
		if !ok {
			return stdErrors.New("expected a sync field name")
		}
		if name == "transaction" {
			if err := decodeTransactions(dec, consume); err != nil {
				return err
			}
			continue
		}
		dst := fields[name]
		if dst == nil {
			// Ignore fields added by future versions of the API.
			dst = new(json.RawMessage)
		}
		if err := dec.Decode(dst); err != nil {
			return err
		}
	}
	if err := expectDelimiter(dec, '}'); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err != nil {
			return err
		}
		return stdErrors.New("unexpected data after sync response")
	}
	if err := validateTimestamp(timestamp); err != nil {
		return err
	}
	result.ServerTimestamp = *timestamp
	return nil
}

func decodeTransactions(dec *json.Decoder, consume func(models.Transaction) error) error {
	if err := expectDelimiter(dec, '['); err != nil {
		return err
	}
	// Reuse the struct but release every reference between rows. A consumer
	// can retain the slices and pointers of any previously delivered value.
	var row models.Transaction
	tx := &row
	for dec.More() {
		row = models.Transaction{}
		if err := dec.Decode(&tx); err != nil {
			return err
		}
		if tx == nil {
			return stdErrors.New("null transaction")
		}
		if err := consume(*tx); err != nil {
			return err
		}
	}
	return expectDelimiter(dec, ']')
}

func expectDelimiter(dec *json.Decoder, want json.Delim) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if token != want {
		return stdErrors.New("unexpected JSON delimiter")
	}
	return nil
}
