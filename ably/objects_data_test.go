//go:build !integration
// +build !integration

package ably_test

import (
	"encoding/json"
	"testing"

	"github.com/ably/ably-go/ably/internal/ablyutil"
	"github.com/ably/ably-go/ably/objects"
)

func TestObjectsData_JSON(t *testing.T) {
	const value = `{"publishedAtMs":1795050600123}`

	t.Run("json", func(t *testing.T) {
		var data objects.Data
		if err := json.Unmarshal([]byte(`{"json":"{\"publishedAtMs\":1795050600123}"}`), &data); err != nil {
			t.Fatal(err)
		}
		if data.JSON == nil || *data.JSON != value {
			t.Fatalf("expected JSON %q, got %v", value, data.JSON)
		}
	})

	t.Run("msgpack", func(t *testing.T) {
		b, err := ablyutil.MarshalMsgpack(map[string]string{"json": value})
		if err != nil {
			t.Fatal(err)
		}
		var data objects.Data
		if err := ablyutil.UnmarshalMsgpack(b, &data); err != nil {
			t.Fatal(err)
		}
		if data.JSON == nil || *data.JSON != value {
			t.Fatalf("expected JSON %q, got %v", value, data.JSON)
		}
	})
}
