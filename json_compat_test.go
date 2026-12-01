package dalgo2http

import (
	"bytes"
	"context"
	jsonv1 "encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestExtractRowsPreservesLegacyJSONCompatibility(t *testing.T) {
	got, err := extractRows([]byte("[{\"id\":1,\"id\":2,\"name\":\"\xff\"}]"), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0]["id"] != float64(2) || got[0]["name"] != "\ufffd" {
		t.Fatalf("legacy JSON rows changed: %#v", got)
	}
	if _, err := extractRows([]byte(`[{"id":1}] []`), ""); err == nil {
		t.Fatal("accepted trailing JSON values")
	}
}

func TestRecordPreservesLegacySnapshotWireFormat(t *testing.T) {
	body := []byte(`{"data":{"z":"<html>&","a":null,"id":1,"id":2}}`)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(body)
	}))
	defer up.Close()
	path, err := Record(context.Background(), up.Client(), countriesCollection(up.URL), map[string]string{"name": "France"}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var env snapshotEnvelope
	if err := jsonv1.Unmarshal(got, &env); err != nil {
		t.Fatal(err)
	}
	env.Body = jsonv1.RawMessage(body)
	want, err := jsonv1.MarshalIndent(env, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("snapshot wire format changed:\ngot %s\nwant %s", got, want)
	}
}

func TestLoadConfigJSONPreservesLegacyFieldMatching(t *testing.T) {
	cfg, err := LoadConfigJSON([]byte(`{"COLLECTIONS":[{"NAME":"things","URLTEMPLATE":"https://example.com/items","KEYFIELD":"id"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Collections) != 1 || cfg.Collections[0].Name != "things" || cfg.Collections[0].KeyField != "id" {
		t.Fatalf("legacy config fields changed: %#v", cfg.Collections)
	}
}
