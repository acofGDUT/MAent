package devicemqtt

import "testing"

func TestGenerateAuthMatchesLegacyBaiduIoTContract(t *testing.T) {
	auth := GenerateAuth("anfekax", "xz_server01", "secret", "MD5")
	if auth.ClientID != "xz_server01" {
		t.Fatalf("ClientID = %q", auth.ClientID)
	}
	if auth.Username != "thingidp@anfekax|xz_server01|0|MD5" {
		t.Fatalf("Username = %q", auth.Username)
	}
	if auth.Password != md5Hex("xz_server01&0&MD5secret") {
		t.Fatalf("Password did not match legacy MD5 contract")
	}
}
