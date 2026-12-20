package auth

import "testing"

func TestAppChatURLCanBeOverridden(t *testing.T) {
	if got := AppChatURL(Global); got[:len("https://api.qoder.sh/algo/api/v2/service/pro/sse/agent_chat_generation")] != "https://api.qoder.sh/algo/api/v2/service/pro/sse/agent_chat_generation" {
		t.Fatalf("global app chat URL = %q", got)
	}
	if got := AppChatURL(CN); got[:len("https://gateway.qoder.com.cn/algo/api/v2/service/pro/sse/agent_chat_generation")] != "https://gateway.qoder.com.cn/algo/api/v2/service/pro/sse/agent_chat_generation" {
		t.Fatalf("cn app chat URL = %q", got)
	}
}
