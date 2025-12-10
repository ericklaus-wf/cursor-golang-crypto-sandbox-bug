package main

import (
	"encoding/pem"
	"testing"
)

// TestPEMDecode is a minimal test that imports encoding/pem.
// This test will fail to compile in the Cursor sandbox because
// the sandbox blocks access to the encoding/pem directory in
// Go's standard library.
func TestPEMDecode(t *testing.T) {
	// A minimal PEM block for testing
	pemData := []byte(`-----BEGIN TEST-----
dGVzdCBkYXRh
-----END TEST-----`)

	block, _ := pem.Decode(pemData)
	if block == nil {
		t.Fatal("failed to decode PEM block")
	}
	if block.Type != "TEST" {
		t.Errorf("expected type TEST, got %s", block.Type)
	}
}

