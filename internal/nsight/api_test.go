package nsight

import "testing"

func TestDecodeClientResult(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="ISO-8859-1"?><result><items><client><clientid>17</clientid><name>Caf` + "\xe9" + ` &amp; Co</name></client></items></result>`)
	var result ClientResult
	if err := decodeXML(data, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 || result.Items[0].ClientID != 17 || result.Items[0].Name != "Café & Co" {
		t.Fatalf("unexpected clients: %+v", result.Items)
	}
}

func TestDecodeTruncatedXML(t *testing.T) {
	if err := decodeXML([]byte("<result><items>"), &ClientResult{}); err == nil {
		t.Fatal("expected an error for truncated XML")
	}
}
