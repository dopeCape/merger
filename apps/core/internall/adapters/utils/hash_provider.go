package hash_provider

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	auth "github.com/dopeCape/merger/internall/ports/auth"
)

type SHA256Provider struct {
}

func NewSHA256Provider() auth.HashProvider {
	return &SHA256Provider{}
}

func (p *SHA256Provider) GenerateHash(content, salt []byte) (*auth.HashSalt, error) {
	// If no salt is provided, generate a random one
	if len(salt) == 0 {
		salt = make([]byte, 16)
		_, err := rand.Read(salt)
		if err != nil {
			return nil, fmt.Errorf("failed to generate salt: %w", err)
		}
	}

	// Combine content and salt
	salted := append(content, salt...)

	// Generate SHA256 hash
	hasher := sha256.New()
	hasher.Write(salted)
	hash := hasher.Sum(nil)

	// Return the hash and salt as hex strings for database storage
	return &auth.HashSalt{
		Hash: (hex.EncodeToString(hash)),
		Salt: (hex.EncodeToString(salt)),
	}, nil
}

func (p *SHA256Provider) CompareHash(hash, salt, password []byte) error {
	// Decode the stored hex-encoded hash and salt
	decodedHash, err := hex.DecodeString(string(hash))
	if err != nil {
		return fmt.Errorf("failed to decode hash: %w", err)
	}

	decodedSalt, err := hex.DecodeString(string(salt))
	if err != nil {
		return fmt.Errorf("failed to decode salt: %w", err)
	}

	// Create a new hash with the provided password and decoded salt
	hasher := sha256.New()
	hasher.Write(append(password, decodedSalt...))
	newHash := hasher.Sum(nil)

	// Compare the hashes
	if !compareHashes(decodedHash, newHash) {
		return errors.New("password does not match")
	}

	return nil
}

// Helper function to compare two hashes securely (constant time comparison)
func compareHashes(hash1, hash2 []byte) bool {
	// Early return if lengths don't match
	if len(hash1) != len(hash2) {
		return false
	}

	// Constant time comparison to prevent timing attacks
	var diff byte
	for i := 0; i < len(hash1); i++ {
		diff |= hash1[i] ^ hash2[i]
	}

	return diff == 0
}
