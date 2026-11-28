package fetcher

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/tibfox/magi-mongo-indexer/internal/indexer/types"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// INDEXER-DECODE-SKIP-1 (row 96b): the cursor never advances past a contract
// output that does not decode.
func TestProcessContractHoldsBelowUndecodable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		t.Skipf("no test mongo: %v", err)
	}
	defer client.Disconnect(ctx)
	if err := client.Ping(ctx, nil); err != nil {
		t.Skipf("no test mongo: %v", err)
	}
	dbn := fmt.Sprintf("idx_decode_skip_%d", time.Now().UnixNano())
	defer client.Database(dbn).Drop(context.Background())
	cs := client.Database(dbn).Collection("contract_state")
	ok := func(h int64) bson.M {
		return bson.M{"id": fmt.Sprint(h), "block_height": h, "contract_id": "vsc1X", "inputs": bson.A{}, "results": bson.A{bson.M{"ok": true, "logs": bson.A{"x"}}}}
	}
	bad := bson.M{"id": "10", "block_height": int64(10), "contract_id": "vsc1X", "inputs": "not-an-array", "results": bson.A{bson.M{"ok": true, "logs": bson.A{"x"}}}}
	if _, err := cs.InsertMany(ctx, []interface{}{bad, ok(20), ok(30)}); err != nil {
		t.Fatal(err)
	}
	last := map[string]uint64{}
	col := client.Database(dbn).Collection("other")
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("processContract went past the undecodable output at 10 and processed the next one (panicked on the nil SQL db: %v)", r)
			}
		}()
		err = processContract(ctx, nil, cs, col, col, col, types.ContractMapping{Address: "vsc1X"}, last)
	}()
	t.Logf("processContract err=%v lastProcessed=%d", err, last["vsc1X"])
	if last["vsc1X"] >= 10 {
		t.Fatalf("cursor advanced to %d, past the undecodable output at 10 (its logs would never be indexed)", last["vsc1X"])
	}
}
