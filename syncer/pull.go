package syncer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
)

// Client is the read-only subset of the SDK client needed by Pull.
type Client interface {
	FullSync(context.Context) (models.Response, error)
	SyncSince(context.Context, time.Time) (models.Response, error)
}

// Pull fetches and commits one diff. It starts with FullSync when there is
// no checkpoint and otherwise resumes from the committed server seconds.
// Run at most one pull per dataset at a time. No transaction is held over
// the network. On error, reload the checkpoint on the next call. Use
// errors.As to inspect a *ConflictError before retrying an ambiguous edit.
func Pull(ctx context.Context, client Client, store Store, dataset string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	from, err := store.Load(ctx, dataset)
	if err != nil {
		return fmt.Errorf("syncer: load checkpoint: %w", err)
	}

	var resp models.Response
	if from.Found {
		if from.ServerTimestamp <= 0 {
			return errors.New("syncer: invalid stored checkpoint")
		}
		resp, err = client.SyncSince(ctx, time.Unix(from.ServerTimestamp, 0).UTC())
	} else {
		resp, err = client.FullSync(ctx)
	}
	if err != nil {
		return fmt.Errorf("syncer: fetch diff: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if resp.ServerTimestamp <= 0 || resp.ServerTimestamp < from.ServerTimestamp {
		return errors.New("syncer: invalid or regressing server timestamp")
	}
	err = store.Update(ctx, dataset, from, func(tx Tx) error {
		// Compare pending edits only with the final deletion, even when
		// the same diff includes an intermediate update for that key.
		removed := make(map[Key]int64, len(resp.Deletion))
		order := make([]Key, 0, len(resp.Deletion))
		for _, d := range resp.Deletion {
			if err := ctx.Err(); err != nil {
				return err
			}
			key, err := deletionKey(d)
			if err != nil {
				return err
			}
			if _, seen := removed[key]; !seen {
				order = append(order, key)
			}
			removed[key] = d.Stamp
		}
		if err := applyUpdates(ctx, tx, resp, removed); err != nil {
			return err
		}
		for _, key := range order {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := applyRemote(tx, key, Record{Changed: removed[key]}); err != nil {
				return fmt.Errorf("delete %s: %w", key.Type, err)
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return tx.SetCursor(resp.ServerTimestamp)
	})
	if err != nil {
		return fmt.Errorf("syncer: commit diff: %w", err)
	}
	return nil
}

// Only user entities with IDs support permanent removal. Marked
// transactions and reminder markers are ordinary versioned updates.
func deletionKey(d models.Deletion) (Key, error) {
	if d.User <= 0 || d.ID == "" {
		return Key{}, errors.New("incomplete deletion key")
	}
	switch kind := models.EntityType(d.Object); kind {
	case models.EntityTypeAccount, models.EntityTypeTag, models.EntityTypeMerchant,
		models.EntityTypeReminder, models.EntityTypeReminderMarker, models.EntityTypeTransaction:
		return Key{Type: kind, User: d.User, ID: d.ID}, nil
	default:
		return Key{}, errors.New("unsupported deletion type")
	}
}

func applyUpdates(ctx context.Context, tx Tx, resp models.Response, removed map[Key]int64) error {
	put := func(kind models.EntityType, user int, id string, changed int64, value any) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		key := Key{Type: kind, User: user, ID: id}
		if _, deleted := removed[key]; deleted {
			return nil
		}
		data, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("encode %s: %w", kind, err)
		}
		return applyRemote(tx, key, Record{Changed: changed, Data: data})
	}

	system := func(kind models.EntityType, id int, changed int64, value any) error {
		if id <= 0 {
			return fmt.Errorf("invalid %s ID", kind)
		}
		return put(kind, 0, strconv.Itoa(id), changed, value)
	}
	owned := func(kind models.EntityType, user int, id string, changed int64, value any) error {
		if user <= 0 || id == "" {
			return fmt.Errorf("incomplete %s key", kind)
		}
		return put(kind, user, id, changed, value)
	}

	for _, v := range resp.Instrument {
		if err := system(models.EntityTypeInstrument, v.ID, v.Changed, v); err != nil {
			return err
		}
	}
	for _, v := range resp.Country {
		if err := system(models.EntityTypeCountry, v.ID, 0, v); err != nil {
			return err
		}
	}
	for _, v := range resp.Company {
		if err := system(models.EntityTypeCompany, v.ID, v.Changed, v); err != nil {
			return err
		}
	}
	for _, v := range resp.User {
		if err := system(models.EntityTypeUser, v.ID, v.Changed, v); err != nil {
			return err
		}
	}
	for _, v := range resp.Account {
		if err := owned(models.EntityTypeAccount, v.User, v.ID, v.Changed, v); err != nil {
			return err
		}
	}
	for _, v := range resp.Tag {
		if err := owned(models.EntityTypeTag, v.User, v.ID, v.Changed, v); err != nil {
			return err
		}
	}
	for _, v := range resp.Merchant {
		if err := owned(models.EntityTypeMerchant, v.User, v.ID, v.Changed, v); err != nil {
			return err
		}
	}
	for _, v := range resp.Budget {
		if v.Date == "" || !v.Tag.IsSet() {
			return errors.New("syncer: incomplete budget key")
		}
		id, err := json.Marshal([2]any{v.Date, v.Tag})
		if err != nil {
			return err
		}
		if err := owned(models.EntityTypeBudget, v.User, string(id), v.Changed, v); err != nil {
			return err
		}
	}
	for _, v := range resp.Reminder {
		if err := owned(models.EntityTypeReminder, v.User, v.ID, v.Changed, v); err != nil {
			return err
		}
	}
	for _, v := range resp.ReminderMarker {
		if err := owned(models.EntityTypeReminderMarker, v.User, v.ID, v.Changed, v); err != nil {
			return err
		}
	}
	for _, v := range resp.Transaction {
		if err := owned(models.EntityTypeTransaction, v.User, v.ID, v.Changed, v); err != nil {
			return err
		}
	}
	return nil
}
