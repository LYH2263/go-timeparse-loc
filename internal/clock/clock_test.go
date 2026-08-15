
package clock

import (
	"testing"
	"time"
)

func TestParseLocal(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	got, err := ParseLocal("2006-01-02 15:04:05", "2024-06-01 12:00:00", loc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Location() != loc {
		t.Fatalf("loc=%v", got.Location())
	}
	if got.Hour() != 12 {
		t.Fatalf("hour=%d", got.Hour())
	}
}
