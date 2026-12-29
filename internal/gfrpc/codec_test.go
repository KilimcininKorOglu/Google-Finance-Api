package gfrpc

import "testing"

// The batchexecute wire format: an anti-XSSI ")]}'" prefix, then alternating
// hex length lines and JSON lines. Only "wrb.fr" rows carry RPC results, and
// their third element is normally a JSON-encoded string.
func TestParseResponseWireFormat(t *testing.T) {
	raw := ")]}'\n\n" +
		"9a\n" +
		`[["wrb.fr","xh8wxf","[[1,2]]",null,null,null,"generic"],["wrb.fr","HqGpWd",[3,4],null],["di",42],["af.httprm",41,"123",1]]` + "\n" +
		"19\n" +
		`[["e",4,null,null,123]]` + "\n"

	results, err := ParseResponse(raw)
	if err != nil {
		t.Fatalf("ParseResponse: %v", err)
	}

	want := map[string]string{
		"xh8wxf": "[[1,2]]", // string payload, decoded a second time
		"HqGpWd": "[3,4]",   // non-string payload, kept as is
	}
	if len(results) != len(want) {
		t.Fatalf("got %d results %v, want %d", len(results), results, len(want))
	}
	for _, r := range results {
		if got, ok := want[r.ID]; !ok || string(r.Data) != got {
			t.Errorf("result %s = %s, want %q", r.ID, r.Data, want[r.ID])
		}
	}
}
