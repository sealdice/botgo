package event

import "testing"

func TestParseDataAcceptsOnlyOfficialDEnvelope(t *testing.T) {
	type payload struct {
		Value string `json:"value"`
	}

	var got payload
	if err := ParseData([]byte(`{"d":{"value":"ok"},"op":0}`), &got); err != nil {
		t.Fatalf("ParseData(d) error = %v", err)
	}
	if got.Value != "ok" {
		t.Fatalf("ParseData(d) value = %q", got.Value)
	}

	got = payload{}
	if err := ParseData([]byte(`{"data":{"value":"unsupported"},"op":0}`), &got); err == nil {
		t.Fatalf("ParseData(data) unexpectedly succeeded: %#v", got)
	}
}
