package conf

import "testing"

// ponytail: v0.5.4 — 全局最大响应时间回落逻辑。旧 conf 文件没有该字段 → 0 → 默认 300。
func TestGetMaxResponseTime(t *testing.T) {
	orig := conf
	defer func() { conf = orig }()

	conf = &Config{}
	if got := GetMaxResponseTime(); got != DefaultMaxResponseTime {
		t.Fatalf("empty conf: got %d, want %d", got, DefaultMaxResponseTime)
	}
	conf = &Config{MaxResponseTime: 42}
	if got := GetMaxResponseTime(); got != 42 {
		t.Fatalf("explicit value: got %d, want 42", got)
	}
}
