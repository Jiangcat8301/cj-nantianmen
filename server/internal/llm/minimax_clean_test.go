package llm

import (
	"encoding/json"
	"strings"
	"testing"
)

// ponytail: v0.5.5 — fixture 是南天门 communication_log id=203417 记录的
// MiniMax 上游真实响应 content（逐字节复制，含零宽字符与畸形标记）。
const realMiniMaxContent = "{\"query\":\"闹闹 血糖记录 最近一个月 2026年11月 2026年12月 血糖值 餐前 餐后 备注\",\"reason\":\"查找闹闹最近1个月的具体血糖读数、日期及备注\",\"max_tokens\":5000,\"max_chunk_tokens\":1500}]<]minimax[>[<tool_call>\n{\"query\":\"闹闹 胰岛素注射记录 最近一个月 2026年11月 2026年12月 注射时间 剂量 胰岛素类型 备注\",\"reason\":\"查找闹闹最近1个月的具体胰岛素注射事件、剂量、时间及备注\",\"max_tokens\":5000,\"max_chunk_tokens\":1500}]<]minimax[>[<tool_call>\n{\"query\":\"blood-sugar-record 闹闹 记录 血糖 胰岛素\",\"reason\":\"定位blood-sugar-record中属于闹闹的血糖和胰岛素记录，并避免与physique-record混淆\",\"max_tokens\":4000,\"max_chunk_tokens\":1200}]<]minimax[>[<tool_call>\n{\"query\":\"physique-record 蒋成龙 体重 体脂率 闹闹 区分\",\"reason\":\"确认physique-record属于蒋成龙而非闹闹，防止将身体数据混入闹闹血糖记录\",\"max_tokens\":3000,\"max_chunk_tokens\":1000}]<]minimax[>[<tool_call>\n# 闹闹血糖状态追踪\n\n## 检索结果\n\n本次检索没有返回能够逐条核实的原始记录。"

// 上游真实 content 里的标记是 <]minimax[>[<tool_call>（开标记带零宽字符，
// 且【没有】闭标签）。旧实现要求闭标签 → 匹配失败 → 标记原样透传。
func TestParseMinimaxToolCalls_RealUpstreamContent(t *testing.T) {
	cleaned, tcs := parseMinimaxToolCalls(realMiniMaxContent)

	if strings.Contains(cleaned, "minimax") {
		t.Fatalf("cleaned content still contains minimax marker: %q", cleaned)
	}
	if strings.Contains(cleaned, "tool_call") {
		t.Fatalf("cleaned content still contains tool_call marker: %q", cleaned)
	}
	// 下游（hindsight）要 json.loads(content) 成功 → 必须是单个 JSON 对象
	if !json.Valid([]byte(cleaned)) {
		t.Fatalf("cleaned content is not valid JSON: %q", cleaned)
	}
	var obj map[string]interface{}
	if err := json.Unmarshal([]byte(cleaned), &obj); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if obj["query"] == nil {
		t.Fatalf("expected query field, got %v", obj)
	}
	// 没有 invoke 包裹 → 不该凭空造出 tool_calls
	if len(tcs) != 0 {
		t.Fatalf("expected no tool_calls, got %d: %v", len(tcs), tcs)
	}
}

// invoke 包裹式（anthropic 端点的老格式）仍要能解析出 tool_calls。
func TestParseMinimaxToolCalls_InvokeWrapped(t *testing.T) {
	text := `]<]minimax[>[<tool_call><invoke name="recall"><query>闹闹血糖</query></invoke></tool_call>`
	cleaned, tcs := parseMinimaxToolCalls(text)
	if len(tcs) != 1 {
		t.Fatalf("expected 1 tool_call, got %d: %v", len(tcs), tcs)
	}
	if tcs[0]["function"].(map[string]string)["name"] != "recall" {
		t.Fatalf("wrong tool name: %v", tcs[0])
	}
	if strings.Contains(cleaned, "minimax") || strings.Contains(cleaned, "tool_call") {
		t.Fatalf("markers left in cleaned: %q", cleaned)
	}
}

// 非 MiniMax 内容必须原样返回（零行为变化）。
func TestParseMinimaxToolCalls_PassthroughPlainJSON(t *testing.T) {
	plain := `{"facts":[{"fact_id":"F1","about":"x"}]}`
	cleaned, tcs := parseMinimaxToolCalls(plain)
	if cleaned != plain || len(tcs) != 0 {
		t.Fatalf("plain JSON must pass through unchanged, got %q / %v", cleaned, tcs)
	}
}

// CleanMiniMaxOpenAIResponse：非 minimax provider 原样返回（同一 map 引用）。
func TestCleanMiniMaxOpenAIResponse_NonMiniMaxUntouched(t *testing.T) {
	data := map[string]interface{}{
		"choices": []interface{}{map[string]interface{}{
			"message":       map[string]interface{}{"content": realMiniMaxContent},
			"finish_reason": "stop",
		}},
	}
	out := CleanMiniMaxOpenAIResponse(data, "Deepseek")
	msg := out["choices"].([]interface{})[0].(map[string]interface{})["message"].(map[string]interface{})
	if msg["content"].(string) != realMiniMaxContent {
		t.Fatalf("non-minimax provider must not be modified")
	}
}

// CleanMiniMaxOpenAIResponse：minimax provider → content 被清理成合法 JSON。
func TestCleanMiniMaxOpenAIResponse_MiniMaxCleaned(t *testing.T) {
	data := map[string]interface{}{
		"choices": []interface{}{map[string]interface{}{
			"message":       map[string]interface{}{"content": realMiniMaxContent},
			"finish_reason": "stop",
		}},
	}
	out := CleanMiniMaxOpenAIResponse(data, "MiniMax-CodingPlan")
	msg := out["choices"].([]interface{})[0].(map[string]interface{})["message"].(map[string]interface{})
	c := msg["content"].(string)
	if !json.Valid([]byte(c)) {
		t.Fatalf("cleaned content not valid JSON: %q", c)
	}
	if strings.Contains(c, "minimax") {
		t.Fatalf("marker survived: %q", c)
	}
}
