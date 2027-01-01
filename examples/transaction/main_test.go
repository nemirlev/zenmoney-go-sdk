package main

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func TestTransactionLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		server := &localDiff{cursor: 200}
		now := time.Now().Unix()
		require.NoError(t, run(t.Context(), server, server.cursor))
		require.Len(t, server.requests, 4)
		require.Len(t, server.requests[0].Transaction, 1)
		created := server.requests[0].Transaction[0]
		require.NoError(t, created.ValidateForWrite())
		require.True(t, created.IsExpense())
		require.Equal(t, models.MustParseAmount("4.50"), created.Outcome)
		require.Equal(t, now, created.Created)
		require.Equal(t, now, created.Changed)
		edited := created
		edited.Changed++
		edited.Outcome = models.MustParseAmount("5.25")
		deleted := edited
		deleted.Changed++
		deleted.Deleted = true

		require.Equal(t, []models.Request{
			{CurrentClientTimestamp: now, ServerTimestamp: 200, Transaction: []models.Transaction{created}},
			{CurrentClientTimestamp: now + 1, ServerTimestamp: 217, Transaction: []models.Transaction{edited}},
			{CurrentClientTimestamp: now + 2, ServerTimestamp: 234, Transaction: []models.Transaction{deleted}},
			{CurrentClientTimestamp: now + 3, ServerTimestamp: 251, Deletion: []models.Deletion{{
				Object: "transaction", ID: created.ID, User: created.User, Stamp: now + 3,
			}}},
		}, server.requests)
		require.Equal(t, int64(268), server.cursor)
	})
}
