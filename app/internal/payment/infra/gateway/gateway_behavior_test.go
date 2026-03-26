package gateway

import "testing"

func TestLoadGatewayBehaviorFromEnv(t *testing.T) {
	t.Setenv("GATEWAY_FORCE_RESPONSE_CODE", "05")
	t.Setenv("GATEWAY_FORCE_CLOSE_CONNECTION", "true")

	got := loadGatewayBehaviorFromEnv()

	if got.forcedResponseCode != "05" {
		t.Fatalf("forcedResponseCode = %q, want %q", got.forcedResponseCode, "05")
	}
	if !got.forceCloseConn {
		t.Fatal("forceCloseConn = false, want true")
	}
}

func TestLoadGatewayBehaviorFromEnvIgnoresInvalidResponseCode(t *testing.T) {
	t.Setenv("GATEWAY_FORCE_RESPONSE_CODE", "ERR")

	got := loadGatewayBehaviorFromEnv()

	if got.forcedResponseCode != "" {
		t.Fatalf("forcedResponseCode = %q, want empty", got.forcedResponseCode)
	}
}
