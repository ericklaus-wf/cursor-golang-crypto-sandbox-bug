// Package main demonstrates the Cursor sandbox issue with crypto/pem.
//
// The Cursor agent sandbox blocks access to files and directories containing
// "pem" in the path, including Go's standard library encoding/pem package.
// This causes Go compilation to fail with:
//
//	package encoding/pem is not in std
package main

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
)

func main() {
	// This code imports encoding/pem (directly and via crypto/x509)
	// which will fail to compile in the Cursor sandbox.
	fmt.Println("encoding/pem imported successfully")
	_ = pem.Decode
	_ = x509.ParseCertificate
}

