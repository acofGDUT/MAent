package devicemqtt

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

type AuthInfo struct {
	ClientID  string
	Username  string
	Password  string
	Timestamp int64
}

func GenerateAuth(iotCoreID, deviceKey, deviceSecret, algorithm string) AuthInfo {
	algorithm = strings.ToUpper(strings.TrimSpace(algorithm))
	if algorithm == "" {
		algorithm = "MD5"
	}
	timestamp := int64(0)
	clientID := deviceKey
	if len(clientID) > 23 {
		clientID = clientID[:23]
	}
	username := fmt.Sprintf("thingidp@%s|%s|%d|%s", iotCoreID, deviceKey, timestamp, algorithm)
	signContent := fmt.Sprintf("%s&%d&%s%s", deviceKey, timestamp, algorithm, deviceSecret)
	password := md5Hex(signContent)
	if algorithm == "SHA256" {
		password = hmacSHA256Hex(deviceSecret, signContent)
	}
	return AuthInfo{ClientID: clientID, Username: username, Password: password, Timestamp: timestamp}
}

func md5Hex(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

func hmacSHA256Hex(secret, value string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}
