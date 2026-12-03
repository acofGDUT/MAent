package rtc

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"math"
	"time"
)

func generatePermanentRTCToken(appID, appKey, roomID, userID string) (string, error) {
	if appID == "" || appKey == "" || roomID == "" || userID == "" {
		return "", errors.New("VOLC_RTC_TOKEN_CONFIG_INCOMPLETE")
	}
	issuedAt := int32(time.Now().Unix())
	const expireAt int32 = 0
	nonce := randomInt32()
	msg := &bytes.Buffer{}
	putInt32(msg, nonce)
	putInt32(msg, issuedAt)
	putInt32(msg, expireAt)
	putString(msg, roomID)
	putString(msg, userID)
	putIntMap(msg, map[int16]int32{
		0: expireAt,
		1: expireAt,
		2: expireAt,
		3: expireAt,
		4: expireAt,
	})
	signature := hmacSHA256([]byte(appKey), msg.Bytes())
	content := &bytes.Buffer{}
	putBytes(content, msg.Bytes())
	putBytes(content, signature)
	return "001" + appID + base64.StdEncoding.EncodeToString(content.Bytes()), nil
}

func putInt32(buf *bytes.Buffer, value int32) {
	_ = binary.Write(buf, binary.LittleEndian, value)
}

func putInt16(buf *bytes.Buffer, value int16) {
	_ = binary.Write(buf, binary.LittleEndian, value)
}

func putBytes(buf *bytes.Buffer, value []byte) {
	if len(value) > math.MaxInt16 {
		value = value[:math.MaxInt16]
	}
	putInt16(buf, int16(len(value)))
	_, _ = buf.Write(value)
}

func putString(buf *bytes.Buffer, value string) {
	putBytes(buf, []byte(value))
}

func putIntMap(buf *bytes.Buffer, values map[int16]int32) {
	keys := []int16{0, 1, 2, 3, 4}
	putInt16(buf, int16(len(values)))
	for _, key := range keys {
		if value, ok := values[key]; ok {
			putInt16(buf, key)
			putInt32(buf, value)
		}
	}
}

func randomInt32() int32 {
	var raw [4]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return int32(time.Now().UnixNano())
	}
	return int32(binary.LittleEndian.Uint32(raw[:]))
}

func hmacSHA256(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(data)
	return mac.Sum(nil)
}
