package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
)

const benchmarkCursor = 1_750_000_000

// Generate one row at a time so setup doesn't retain a second transaction slice.
func fullSyncPayload(b *testing.B, rows int) []byte {
	b.Helper()
	var buf bytes.Buffer
	buf.Grow(rows * 750)
	buf.WriteString(`{"transaction":[`)
	enc := json.NewEncoder(&buf)
	account := "00000000-0000-4000-8000-000000000001"
	for i := range rows {
		if i > 0 {
			buf.WriteByte(',')
		}
		stamp := int64(benchmarkCursor - rows + i)
		payee := fmt.Sprintf("Coffee shop %02d", i%50)
		// Keep the v3 benchmark's wire payload, including nulls and zero values.
		tx := models.Transaction{
			ID: fmt.Sprintf("00000000-0000-4000-8001-%012d", i), User: 42,
			Created: stamp, Changed: stamp, Date: time.Unix(stamp, 0).UTC().Format(time.DateOnly),
			Payee: models.Value(payee), OriginalPayee: models.Value(payee),
			Source: models.Value("import"), Viewed: models.Value(i%2 == 0), Hold: models.Value(false),
			Outcome:          models.MustParseAmount(fmt.Sprintf("%d.%02d", 1+i%5000/100, i%100)),
			IncomeInstrument: 1, OutcomeInstrument: 1,
			IncomeAccount: account, OutcomeAccount: models.Value(account),
			Tag:    models.Value([]string{"00000000-0000-4000-8002-000000000001"}),
			QRCode: models.Null[string](), Comment: models.Null[string](),
			OpIncome: models.Value(models.Amount{}), OpOutcome: models.Value(models.Amount{}),
			OpIncomeInstrument: models.Null[int](), OpOutcomeInstrument: models.Null[int](),
			Latitude: models.Null[float64](), Longitude: models.Null[float64](),
			Merchant: models.Null[string](), ReminderMarker: models.Null[string](),
			IncomeBankID: models.Null[string](), OutcomeBankID: models.Null[string](),
		}
		if err := enc.Encode(tx); err != nil {
			b.Fatal(err)
		}
	}
	fmt.Fprintf(&buf, `],"serverTimestamp":%d}`, benchmarkCursor)
	return buf.Bytes()
}

func BenchmarkFullSync(b *testing.B) {
	benchmarkFullSync(b, false)
}

func BenchmarkFullSyncStream(b *testing.B) {
	benchmarkFullSync(b, true)
}

func benchmarkFullSync(b *testing.B, stream bool) {
	for _, rows := range []int{1_000, 10_000, 100_000} {
		b.Run(fmt.Sprintf("%d", rows), func(b *testing.B) {
			payload := fullSyncPayload(b, rows)
			httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				_ = req.Body.Close()
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewReader(payload)),
				}, nil
			})}
			client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient), api.WithMaxResponseSize(128<<20))
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.SetBytes(int64(len(payload)))
			b.Logf("%d bytes", len(payload))
			for b.Loop() {
				var resp models.Response
				count := 0
				if stream {
					req := models.Request{CurrentClientTimestamp: time.Now().Unix()}
					resp, err = client.SyncTransactions(b.Context(), req, func(context.Context, models.Transaction) error {
						count++
						return nil
					})
				} else {
					resp, err = client.FullSync(b.Context())
					count = len(resp.Transaction)
				}
				if err != nil {
					b.Fatal(err)
				}
				if count != rows || resp.ServerTimestamp != benchmarkCursor {
					b.Fatalf("decoded %d rows, cursor %d", count, resp.ServerTimestamp)
				}
			}
		})
	}
}
