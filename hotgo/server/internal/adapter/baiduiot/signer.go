package baiduiot

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

const (
	bceAuthVersion      = "bce-auth-v1"
	bceSignatureExpires = 1800
	bceTimeFormat       = "2006-01-02T15:04:05Z"
)

func signBCERequest(request *http.Request, accessKey, secretKey string, now time.Time) {
	timestamp := now.UTC().Format(bceTimeFormat)
	request.Header.Set("X-Bce-Date", timestamp)

	headers := map[string]string{
		"host":       request.URL.Host,
		"x-bce-date": timestamp,
	}
	if contentType := request.Header.Get("Content-Type"); contentType != "" {
		headers["content-type"] = contentType
	}
	headerNames := make([]string, 0, len(headers))
	for name := range headers {
		headerNames = append(headerNames, name)
	}
	sort.Strings(headerNames)
	canonicalHeaders := make([]string, 0, len(headerNames))
	for _, name := range headerNames {
		canonicalHeaders = append(canonicalHeaders, bceNormalize(name)+":"+bceNormalize(headers[name]))
	}

	authPrefix := fmt.Sprintf("%s/%s/%s/%d", bceAuthVersion, accessKey, timestamp, bceSignatureExpires)
	signingKey := hmacSHA256Hex([]byte(secretKey), authPrefix)
	canonicalRequest := strings.Join([]string{
		strings.ToUpper(request.Method),
		canonicalURI(request.URL.EscapedPath()),
		canonicalQuery(request.URL.Query()),
		strings.Join(canonicalHeaders, "\n"),
	}, "\n")
	signature := hmacSHA256Hex([]byte(signingKey), canonicalRequest)
	authorization := strings.Join([]string{
		authPrefix,
		strings.Join(headerNames, ";"),
		signature,
	}, "/")
	request.Header.Set("Authorization", authorization)
}

func canonicalURI(path string) string {
	if path == "" {
		return "/"
	}
	parts := strings.Split(path, "/")
	for index, part := range parts {
		parts[index] = bceNormalize(part)
	}
	result := strings.Join(parts, "/")
	if !strings.HasPrefix(result, "/") {
		result = "/" + result
	}
	return result
}

func canonicalQuery(values map[string][]string) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		if !strings.EqualFold(key, "authorization") {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0)
	for _, key := range keys {
		items := append([]string(nil), values[key]...)
		if len(items) == 0 {
			items = []string{""}
		}
		sort.Strings(items)
		for _, value := range items {
			parts = append(parts, bceNormalize(key)+"="+bceNormalize(value))
		}
	}
	return strings.Join(parts, "&")
}

func bceNormalize(value string) string {
	const unreserved = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~"
	var builder strings.Builder
	for _, valueByte := range []byte(value) {
		if strings.IndexByte(unreserved, valueByte) >= 0 {
			builder.WriteByte(valueByte)
			continue
		}
		builder.WriteString(fmt.Sprintf("%%%02X", valueByte))
	}
	return builder.String()
}

func hmacSHA256Hex(key []byte, value string) string {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}
