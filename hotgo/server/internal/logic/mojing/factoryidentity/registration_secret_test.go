package factoryidentity

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

const testManufacturedAtMS int64 = 1783992600000

func TestRegistrationSecretEncryptsClaimsAsOneAlphanumericString(t *testing.T) {
	key := strings.Repeat("factory-encryption-key-", 3)
	batchID := "MJ-20260714-001"
	first, issued, err := IssueRegistrationSecret(key, batchID, testManufacturedAtMS)
	if err != nil {
		t.Fatalf("IssueRegistrationSecret: %v", err)
	}
	second, _, err := IssueRegistrationSecret(key, batchID, testManufacturedAtMS)
	if err != nil {
		t.Fatalf("IssueRegistrationSecret second: %v", err)
	}
	if first == second {
		t.Fatal("AES-GCM credentials reused the same random nonce")
	}
	for _, secret := range []string{first, second} {
		if !strings.HasPrefix(secret, "mrs4") {
			t.Fatalf("unexpected registration secret format: %q", secret)
		}
		for _, char := range secret {
			if (char < '0' || char > '9') && (char < 'A' || char > 'Z') && (char < 'a' || char > 'z') {
				t.Fatalf("registration secret contains non-alphanumeric character %q: %q", char, secret)
			}
		}
		if strings.Contains(secret, strconv.FormatInt(testManufacturedAtMS, 10)) || strings.Contains(secret, tokenEncoding.EncodeToString([]byte(batchID))) {
			t.Fatalf("registration secret leaked plaintext claims: %q", secret)
		}
		verified, err := VerifyRegistrationSecret(secret, key)
		if err != nil {
			t.Fatalf("VerifyRegistrationSecret: %v", err)
		}
		if verified.Version != 4 || verified.BatchID != issued.BatchID || verified.ManufacturedAtMS != testManufacturedAtMS {
			t.Fatalf("verified claims = %#v, issued = %#v", verified, issued)
		}
	}
}

func TestRegistrationSecretRejectsTamperedCiphertext(t *testing.T) {
	key := strings.Repeat("factory-encryption-key-", 3)
	secret, _, err := IssueRegistrationSecret(key, "MJ-20260714-001", testManufacturedAtMS)
	if err != nil {
		t.Fatal(err)
	}
	replacement := "A"
	if strings.HasSuffix(secret, replacement) {
		replacement = "B"
	}
	tampered := secret[:len(secret)-1] + replacement
	if _, err := VerifyRegistrationSecret(tampered, key); err == nil {
		t.Fatal("tampered registration secret was accepted")
	}
}

func TestVerifyRegistrationSecretAcceptsLegacyMrs3(t *testing.T) {
	key := strings.Repeat("factory-encryption-key-", 3)
	batchPart := tokenEncoding.EncodeToString([]byte("MJ-20260714-001"))
	signingPart := legacyMrs3Prefix + strconv.FormatInt(testManufacturedAtMS, 10) + fmt.Sprintf("%03d", len(batchPart)) + batchPart
	legacySecret := signingPart + signHex(signingPart, key)
	claims, err := VerifyRegistrationSecret(legacySecret, key)
	if err != nil || claims.Version != 3 || claims.BatchID != "MJ-20260714-001" || claims.ManufacturedAtMS != testManufacturedAtMS {
		t.Fatalf("legacy mrs3 claims=%#v err=%v", claims, err)
	}
}

func TestVerifyRegistrationSecretAcceptsLegacyMrs2(t *testing.T) {
	key := strings.Repeat("factory-encryption-key-", 3)
	batchPart := tokenEncoding.EncodeToString([]byte("MJ-20260714-001"))
	signingPart := strings.Join([]string{legacyMrs2Prefix, strconv.FormatInt(testManufacturedAtMS, 10), batchPart}, "_")
	legacySecret := signingPart + "_" + signHex(signingPart, key)
	claims, err := VerifyRegistrationSecret(legacySecret, key)
	if err != nil || claims.Version != 2 || claims.BatchID != "MJ-20260714-001" || claims.ManufacturedAtMS != testManufacturedAtMS {
		t.Fatalf("legacy mrs2 claims=%#v err=%v", claims, err)
	}
}

func TestVerifyRegistrationSecretAcceptsLegacyMrs1(t *testing.T) {
	key := strings.Repeat("factory-encryption-key-", 3)
	payload, err := json.Marshal(legacyRegistrationPayload{
		Version: 1, BatchID: "MJ-20260714-001", ManufacturedAt: "2026-07-14T09:30:00+08:00",
	})
	if err != nil {
		t.Fatal(err)
	}
	payloadPart := base64.RawURLEncoding.EncodeToString(payload)
	legacySecret := "mrs1." + payloadPart + "." + signBase64(payloadPart, key)
	claims, err := VerifyRegistrationSecret(legacySecret, key)
	if err != nil || claims.Version != 1 || claims.ManufacturedAtMS != testManufacturedAtMS {
		t.Fatalf("legacy mrs1 claims=%#v err=%v", claims, err)
	}
}
