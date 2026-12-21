package auth

import (
	"encoding/base64"
	"testing"
)

func TestGenerateAppRuntimeFieldsShape(t *testing.T) {
	info, key, err := GenerateAppRuntimeFields("uid-1", "jt-test-token", "org-1", nil, true)
	if err != nil {
		t.Fatalf("GenerateAppRuntimeFields: %v", err)
	}
	infoBytes, err := base64.StdEncoding.DecodeString(info)
	if err != nil || len(infoBytes) == 0 || len(infoBytes)%16 != 0 {
		t.Fatalf("encrypt_user_info is not block-aligned base64: len=%d err=%v", len(infoBytes), err)
	}
	keyBytes, err := base64.StdEncoding.DecodeString(key)
	if err != nil || len(keyBytes) != 128 {
		t.Fatalf("RSA key length = %d, err=%v, want 128", len(keyBytes), err)
	}
	info2, key2, err := GenerateAppRuntimeFields("uid-1", "jt-test-token", "org-1", nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if info == info2 || key == key2 {
		t.Fatal("runtime fields should use fresh randomness per call")
	}
}
