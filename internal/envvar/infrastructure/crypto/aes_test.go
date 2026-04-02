package crypto

import "testing"

func TestAESEncryptor_RoundTrip(t *testing.T) {
	enc, err := NewAESEncryptor("12345678901234567890123456789012") // 32 bytes
	if err != nil {
		t.Fatalf("NewAESEncryptor() error = %v", err)
	}
	plaintext := "my-secret-api-key-12345"
	ciphertext, err := enc.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt() error = %v", err)
	}
	if ciphertext == plaintext {
		t.Error("ciphertext should differ from plaintext")
	}
	decrypted, err := enc.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt() error = %v", err)
	}
	if decrypted != plaintext {
		t.Errorf("Decrypt() = %q, want %q", decrypted, plaintext)
	}
}

func TestAESEncryptor_InvalidKeyLength(t *testing.T) {
	_, err := NewAESEncryptor("short-key")
	if err == nil {
		t.Error("expected error for invalid key length")
	}
}
