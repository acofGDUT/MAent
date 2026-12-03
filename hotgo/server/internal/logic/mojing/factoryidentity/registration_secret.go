package factoryidentity

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	registrationSecretPrefix = "mrs4"
	legacyMrs3Prefix         = "mrs3"
	legacyMrs2Prefix         = "mrs2"
	legacyMrs1Prefix         = "mrs1"

	legacyTimestampLength = 13
	legacyBatchLengthSize = 3
	legacySignatureLength = sha256.Size * 2
	plainHeaderLength     = 10
)

var tokenEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

type RegistrationClaims struct {
	Version          int       `json:"v"`
	BatchID          string    `json:"batch_id"`
	ManufacturedAtMS int64     `json:"manufactured_at"`
	ManufacturedAt   time.Time `json:"-"`
}

type legacyRegistrationPayload struct {
	Version        int    `json:"v"`
	BatchID        string `json:"batch_id"`
	ManufacturedAt string `json:"manufactured_at"`
}

// IssueRegistrationSecret encrypts the batch and manufacture timestamp with
// AES-256-GCM, then returns mrs4 followed directly by Base32 ciphertext. The
// output contains only letters and digits and has no separators.
func IssueRegistrationSecret(rootKey, batchID string, manufacturedAtMS int64) (string, RegistrationClaims, error) {
	key := strings.TrimSpace(rootKey)
	batch := strings.TrimSpace(batchID)
	if len(key) < 32 {
		return "", RegistrationClaims{}, errors.New("registration root key must contain at least 32 characters")
	}
	if batch == "" || len(batch) > 128 {
		return "", RegistrationClaims{}, errors.New("factory batch id must contain 1 to 128 characters")
	}
	if len(strconv.FormatInt(manufacturedAtMS, 10)) != legacyTimestampLength {
		return "", RegistrationClaims{}, errors.New("factory manufactured_at must be a 13-digit Unix millisecond timestamp")
	}
	gcm, err := registrationGCM(key)
	if err != nil {
		return "", RegistrationClaims{}, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", RegistrationClaims{}, fmt.Errorf("generate registration nonce: %w", err)
	}
	batchBytes := []byte(batch)
	plain := make([]byte, plainHeaderLength+len(batchBytes))
	binary.BigEndian.PutUint64(plain[:8], uint64(manufacturedAtMS))
	binary.BigEndian.PutUint16(plain[8:10], uint16(len(batchBytes)))
	copy(plain[plainHeaderLength:], batchBytes)
	ciphertext := gcm.Seal(nil, nonce, plain, []byte(registrationSecretPrefix))
	packed := append(nonce, ciphertext...)
	secret := registrationSecretPrefix + tokenEncoding.EncodeToString(packed)
	return secret, RegistrationClaims{
		Version:          4,
		BatchID:          batch,
		ManufacturedAtMS: manufacturedAtMS,
		ManufacturedAt:   time.UnixMilli(manufacturedAtMS).UTC(),
	}, nil
}

// VerifyRegistrationSecret decrypts current mrs4 credentials and retains
// verification support for previously issued mrs3, mrs2, and mrs1 values.
func VerifyRegistrationSecret(secret, rootKey string) (RegistrationClaims, error) {
	key := strings.TrimSpace(rootKey)
	if len(key) < 32 {
		return RegistrationClaims{}, errors.New("registration root key must contain at least 32 characters")
	}
	value := strings.TrimSpace(secret)
	if strings.HasPrefix(value, registrationSecretPrefix) {
		return decryptCurrentSecret(value, key)
	}
	if strings.HasPrefix(value, legacyMrs3Prefix) {
		return verifyLegacyMrs3Secret(value, key)
	}
	if strings.HasPrefix(value, legacyMrs2Prefix+"_") {
		return verifyLegacyMrs2Secret(value, key)
	}
	if strings.HasPrefix(value, legacyMrs1Prefix+".") {
		return verifyLegacyMrs1Secret(value, key)
	}
	return RegistrationClaims{}, errors.New("unsupported registration secret format")
}

func registrationGCM(rootKey string) (cipher.AEAD, error) {
	derivedKey := sha256.Sum256([]byte(rootKey))
	block, err := aes.NewCipher(derivedKey[:])
	if err != nil {
		return nil, fmt.Errorf("create registration cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create registration gcm: %w", err)
	}
	return gcm, nil
}

func decryptCurrentSecret(secret, rootKey string) (RegistrationClaims, error) {
	encoded := strings.TrimPrefix(secret, registrationSecretPrefix)
	packed, err := tokenEncoding.DecodeString(encoded)
	if err != nil {
		return RegistrationClaims{}, errors.New("registration secret ciphertext is invalid")
	}
	gcm, err := registrationGCM(rootKey)
	if err != nil {
		return RegistrationClaims{}, err
	}
	if len(packed) < gcm.NonceSize()+gcm.Overhead()+plainHeaderLength+1 {
		return RegistrationClaims{}, errors.New("registration secret ciphertext is invalid")
	}
	nonce := packed[:gcm.NonceSize()]
	ciphertext := packed[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, []byte(registrationSecretPrefix))
	if err != nil {
		return RegistrationClaims{}, errors.New("registration secret authentication failed")
	}
	if len(plain) < plainHeaderLength+1 {
		return RegistrationClaims{}, errors.New("registration secret payload is invalid")
	}
	manufacturedRaw := binary.BigEndian.Uint64(plain[:8])
	if manufacturedRaw > math.MaxInt64 {
		return RegistrationClaims{}, errors.New("registration secret manufacture timestamp is invalid")
	}
	manufacturedAtMS := int64(manufacturedRaw)
	if len(strconv.FormatInt(manufacturedAtMS, 10)) != legacyTimestampLength {
		return RegistrationClaims{}, errors.New("registration secret manufacture timestamp is invalid")
	}
	batchLength := int(binary.BigEndian.Uint16(plain[8:10]))
	if batchLength <= 0 || batchLength > 128 || len(plain) != plainHeaderLength+batchLength {
		return RegistrationClaims{}, errors.New("registration secret batch is invalid")
	}
	batchID := string(plain[plainHeaderLength:])
	if strings.TrimSpace(batchID) == "" {
		return RegistrationClaims{}, errors.New("registration secret batch is invalid")
	}
	return RegistrationClaims{
		Version:          4,
		BatchID:          batchID,
		ManufacturedAtMS: manufacturedAtMS,
		ManufacturedAt:   time.UnixMilli(manufacturedAtMS).UTC(),
	}, nil
}

func verifyLegacyMrs3Secret(secret, key string) (RegistrationClaims, error) {
	headerLength := len(legacyMrs3Prefix) + legacyTimestampLength + legacyBatchLengthSize
	if len(secret) < headerLength+1+legacySignatureLength {
		return RegistrationClaims{}, errors.New("unsupported registration secret format")
	}
	timestampStart := len(legacyMrs3Prefix)
	timestampEnd := timestampStart + legacyTimestampLength
	batchLengthEnd := timestampEnd + legacyBatchLengthSize
	batchPartLength, err := strconv.Atoi(secret[timestampEnd:batchLengthEnd])
	if err != nil || batchPartLength <= 0 {
		return RegistrationClaims{}, errors.New("registration secret batch length is invalid")
	}
	batchEnd := batchLengthEnd + batchPartLength
	if len(secret) != batchEnd+legacySignatureLength {
		return RegistrationClaims{}, errors.New("unsupported registration secret format")
	}
	signingPart := secret[:batchEnd]
	wantSignature := signHex(signingPart, key)
	if !hmac.Equal([]byte(secret[batchEnd:]), []byte(wantSignature)) {
		return RegistrationClaims{}, errors.New("registration secret signature is invalid")
	}
	manufacturedAtMS, err := strconv.ParseInt(secret[timestampStart:timestampEnd], 10, 64)
	if err != nil || manufacturedAtMS <= 0 {
		return RegistrationClaims{}, errors.New("registration secret manufacture timestamp is invalid")
	}
	batchBytes, err := tokenEncoding.DecodeString(secret[batchLengthEnd:batchEnd])
	if err != nil {
		return RegistrationClaims{}, errors.New("registration secret batch is invalid")
	}
	batchID := string(batchBytes)
	if strings.TrimSpace(batchID) == "" || len(batchID) > 128 {
		return RegistrationClaims{}, errors.New("registration secret batch is invalid")
	}
	return RegistrationClaims{
		Version:          3,
		BatchID:          batchID,
		ManufacturedAtMS: manufacturedAtMS,
		ManufacturedAt:   time.UnixMilli(manufacturedAtMS).UTC(),
	}, nil
}

func verifyLegacyMrs2Secret(secret, key string) (RegistrationClaims, error) {
	parts := strings.Split(secret, "_")
	if len(parts) != 4 || parts[0] != legacyMrs2Prefix {
		return RegistrationClaims{}, errors.New("unsupported registration secret format")
	}
	signingPart := strings.Join(parts[:3], "_")
	wantSignature := signHex(signingPart, key)
	if !hmac.Equal([]byte(parts[3]), []byte(wantSignature)) {
		return RegistrationClaims{}, errors.New("registration secret signature is invalid")
	}
	manufacturedAtMS, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || manufacturedAtMS <= 0 {
		return RegistrationClaims{}, errors.New("registration secret manufacture timestamp is invalid")
	}
	batchBytes, err := tokenEncoding.DecodeString(parts[2])
	if err != nil {
		return RegistrationClaims{}, errors.New("registration secret batch is invalid")
	}
	batchID := string(batchBytes)
	if strings.TrimSpace(batchID) == "" || len(batchID) > 128 {
		return RegistrationClaims{}, errors.New("registration secret batch is invalid")
	}
	return RegistrationClaims{
		Version:          2,
		BatchID:          batchID,
		ManufacturedAtMS: manufacturedAtMS,
		ManufacturedAt:   time.UnixMilli(manufacturedAtMS).UTC(),
	}, nil
}

func verifyLegacyMrs1Secret(secret, key string) (RegistrationClaims, error) {
	parts := strings.Split(secret, ".")
	if len(parts) != 3 || parts[0] != legacyMrs1Prefix {
		return RegistrationClaims{}, errors.New("unsupported registration secret format")
	}
	wantSignature := signBase64(parts[1], key)
	if !hmac.Equal([]byte(parts[2]), []byte(wantSignature)) {
		return RegistrationClaims{}, errors.New("registration secret signature is invalid")
	}
	encodedPayload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return RegistrationClaims{}, errors.New("registration secret payload is invalid")
	}
	var payload legacyRegistrationPayload
	if err := json.Unmarshal(encodedPayload, &payload); err != nil {
		return RegistrationClaims{}, errors.New("registration secret payload is invalid")
	}
	if payload.Version != 1 || strings.TrimSpace(payload.BatchID) == "" || len(payload.BatchID) > 128 {
		return RegistrationClaims{}, errors.New("registration secret claims are invalid")
	}
	manufacturedAt, err := time.Parse(time.RFC3339, payload.ManufacturedAt)
	if err != nil {
		return RegistrationClaims{}, errors.New("registration secret manufacture time is invalid")
	}
	return RegistrationClaims{
		Version:          1,
		BatchID:          payload.BatchID,
		ManufacturedAtMS: manufacturedAt.UnixMilli(),
		ManufacturedAt:   manufacturedAt,
	}, nil
}

func signHex(value, key string) string {
	digest := hmac.New(sha256.New, []byte(key))
	_, _ = digest.Write([]byte(value))
	return hex.EncodeToString(digest.Sum(nil))
}

func signBase64(value, key string) string {
	digest := hmac.New(sha256.New, []byte(key))
	_, _ = digest.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(digest.Sum(nil))
}
