package parser

import (
	"testing"

	"github.com/tibfox/magi-mongo-indexer/internal/indexer/types"
)

// INDEXER-PARSELOG-NEG-INDEX-PANIC-1 (row 88): a negative field index in the
// mapping config is skipped, not a panic.
func TestParseLogNegativeIndex(t *testing.T) {
	m := types.EventMapping{Parse: "csv", Delimiter: "|", Fields: map[string]string{"a": "-1", "b": "1"}, Schema: map[string]string{"b": "string"}}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ParseLog panicked on a negative index: %v", r)
		}
	}()
	out := ParseLog(m, "x|y|z")
	if _, ok := out["a"]; ok {
		t.Fatal("a negative index produced a value")
	}
	if out["b"] != "y" {
		t.Fatalf("the valid field: %v", out["b"])
	}
}
