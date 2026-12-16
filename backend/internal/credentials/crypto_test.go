package credentials

import (
	"encoding/base64"
	"testing"
)

const testKey = "dGVzdC1rZXktMTIzNDU2Nzg5MA==" // base64 "test-key-1234567890"

func TestEncryptDecryptRoundTrip(t *testing.T) {
	aead, err := New(testKey)
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte(`{"token":"ghp_secret"}`)
	blob, err := Encrypt(aead, plain)
	if err != nil {
		t.Fatal(err)
	}
	if string(blob) == string(plain) {
		t.Fatal("ciphertext contains plaintext")
	}
	out, err := Decrypt(aead, blob)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(plain) {
		t.Fatalf("roundtrip mismatch: %q", out)
	}
}

func TestDecryptWrongKeyFails(t *testing.T) {
	a1, _ := New(testKey)
	a2, _ := New(base64.StdEncoding.EncodeToString([]byte("different-key")))
	blob, _ := Encrypt(a1, []byte("secret"))
	if _, err := Decrypt(a2, blob); err == nil {
		t.Fatal("expected decrypt failure with wrong key")
	}
}

func TestNewRejectsBadKeys(t *testing.T) {
	if _, err := New("not-base64!!!"); err == nil {
		t.Fatal("expected error for non-base64 key")
	}
	if _, err := New(""); err == nil {
		t.Fatal("expected error for empty key")
	}
}

func TestEncryptEmpty(t *testing.T) {
	aead, _ := New(testKey)
	blob, err := Encrypt(aead, nil)
	if err != nil || blob != nil {
		t.Fatal("empty plaintext should encrypt to nil")
	}
}
