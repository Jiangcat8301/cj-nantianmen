package llm

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

type TokenUsage struct {
	InputTokens  int
	OutputTokens int
	CachedTokens int
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case float64: return int(n)
	case int: return n
	case int64: return int(n)
	}
	return 0
}

func ExtractTokensOpenAI(u interface{}) TokenUsage {
	usage, _ := u.(map[string]interface{})
	if usage == nil { return TokenUsage{} }
	get := func(k string) int { if v, ok := usage[k]; ok { return toInt(v) }; return 0 }
	cached := 0
	if d, ok := usage["prompt_tokens_details"].(map[string]interface{}); ok { cached = toInt(d["cached_tokens"]) }
	return TokenUsage{InputTokens: get("prompt_tokens"), OutputTokens: get("completion_tokens"), CachedTokens: cached}
}

func ExtractTokensAnthropic(u interface{}) TokenUsage {
	usage, _ := u.(map[string]interface{})
	if usage == nil { return TokenUsage{} }
	get := func(k string) int { if v, ok := usage[k]; ok { return toInt(v) }; return 0 }
	return TokenUsage{InputTokens: get("input_tokens"), OutputTokens: get("output_tokens"), CachedTokens: get("cache_read_input_tokens") + get("cache_creation_input_tokens")}
}

func OpenaiReqToAnthropic(body map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	if m, ok := body["model"]; ok { out["model"] = m }
	if msgs, ok := body["messages"].([]interface{}); ok {
		var content []map[string]interface{}
		var sys string
		for _, item := range msgs { msg,_ := item.(map[string]interface{}); role,_ := msg["role"].(string)
			c := ""; if s,ok := msg["content"].(string); ok { c = s } else if b,err := json.Marshal(msg["content"]); err==nil { c = string(b) }
			if role == "system" { if sys != "" { sys += "\n" }; sys += c; continue }
			r := "user"; if role == "assistant" { r = "assistant" }
			content = append(content, map[string]interface{}{"role":r,"content":c}) }
		if sys != "" { out["system"] = sys }
		out["messages"] = content }
	for _, f := range []string{"max_tokens","temperature","stream"} { if v, ok := body[f]; ok { out[f] = v } }
	return out
}

func AnthropicReqToOpenai(body map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	if m, ok := body["model"]; ok { out["model"] = m }
	msgs := []map[string]interface{}{}
	if s, ok := body["system"].(string); ok && s != "" { msgs = append(msgs, map[string]interface{}{"role":"system","content":s}) }
	if arr, ok := body["messages"].([]interface{}); ok {
		for _, item := range arr { msg,_ := item.(map[string]interface{}); role,_ := msg["role"].(string)
			r := "user"; if role == "assistant" { r = "assistant" }
			c := ""; if s,ok := msg["content"].(string); ok { c = s } else if b,err := json.Marshal(msg["content"]); err==nil { c = string(b) }
			msgs = append(msgs, map[string]interface{}{"role":r,"content":c}) } }
	out["messages"] = msgs
	for _, f := range []string{"max_tokens","temperature","stream"} { if v, ok := body[f]; ok { out[f] = v } }
	return out
}

var stopReasonMap = map[string]string{"end_turn":"stop","max_tokens":"length","tool_use":"tool_calls","refusal":"content_filter"}

func AnthropicRespToOpenAI(data map[string]interface{}, providerName string) map[string]interface{} {
	blocks,_ := data["content"].([]interface{})
	rawText := ""; for _, b := range blocks { block,_ := b.(map[string]interface{}); if t,ok := block["type"].(string); ok && t=="text" { if txt,ok := block["text"].(string); ok { rawText += txt } } }
	isMiniMax := strings.Contains(strings.ToLower(providerName), "minimax")
	cleanText := rawText; var toolCalls []map[string]interface{}
	if rawText != "" && isMiniMax { cleanText, toolCalls = parseMinimaxToolCalls(rawText) }
	for _, b := range blocks { block,_ := b.(map[string]interface{}); if tc := blockToToolCall(block); tc != nil { toolCalls = append(toolCalls, tc) } }
	stopReason := stopReasonMap[fmt.Sprint(data["stop_reason"])]; if stopReason == "" { stopReason = "stop" }
	finishReason := stopReason; if len(toolCalls) > 0 { finishReason = "tool_calls" }
	result := map[string]interface{}{"id":data["id"],"object":"chat.completion","created":time.Now().Unix(),"model":data["model"],"choices":[]map[string]interface{}{{"index":0,"message":map[string]interface{}{"role":"assistant","content":cleanText},"finish_reason":finishReason}}}
	if len(toolCalls)>0 { result["choices"].([]map[string]interface{})[0]["message"].(map[string]interface{})["tool_calls"] = toolCalls }
	if u,ok := data["usage"].(map[string]interface{}); ok { t := ExtractTokensAnthropic(u); result["usage"] = map[string]int{"prompt_tokens":t.InputTokens,"completion_tokens":t.OutputTokens,"total_tokens":t.InputTokens+t.OutputTokens} }
	return result
}

func OpenaiRespToAnthropic(data map[string]interface{}) map[string]interface{} {
	choices,_ := data["choices"].([]interface{}); msg := map[string]interface{}{}; if len(choices)>0 { if c,ok := choices[0].(map[string]interface{}); ok { if m,ok := c["message"].(map[string]interface{}); ok { msg = m } } }
	return map[string]interface{}{"id":data["id"],"type":"message","role":"assistant","model":data["model"],"content":[]map[string]interface{}{{"type":"text","text":msg["content"]}}}
}

func blockToToolCall(block map[string]interface{}) map[string]interface{} {
	t,_ := block["type"].(string); if t != "tool_use" && t != "server_tool_use" { return nil }
	name,_ := block["name"].(string); input,_ := json.Marshal(block["input"])
	if t == "server_tool_use" { return map[string]interface{}{"id":block["id"],"type":"custom","custom":map[string]string{"name":name,"input":string(input)}} }
	return map[string]interface{}{"id":block["id"],"type":"function","function":map[string]string{"name":name,"arguments":string(input)}}
}

// ponytail: v0.5.5 — MiniMax tool_call 标记有三种变体（逐字节核对过上游实际发的字节）：
//   ① "<]minimax[>["            分隔符（后面紧跟下一个 JSON 段）
//   ② "<tool_call>"            开标记（部分变体在 < 后带零宽字符 U+200B）
//   ③ "</tool_call>"           闭标记 —— 上游 openai 兼容端点【不发】这个！
// 旧 regex 要求 ②③ 成对出现，所以上游只发 ② 时整段匹配失败 → 标记原样透传给下游，
// 下游 json.loads 直接炸（"Extra data"）。这里改成按 ① 切段 + 每段独立解析，闭标记可有可无。
const (
	minimaxSep       = "<]minimax[>["
	minimaxToolOpen  = "<\u200b?tool_call>"
	minimaxToolClose = "</\u200b?tool_call>"
)

var minimaxSepRe       = regexp.MustCompile(`<\]minimax\[>\[`)
var minimaxToolOpenRe  = regexp.MustCompile(minimaxToolOpen)
var minimaxToolCloseRe = regexp.MustCompile(minimaxToolClose)

var invokeRe = regexp.MustCompile(`<invoke\s+name="([^"]+)">(.*?)</invoke>`)
var paramRe  = regexp.MustCompile(`<(query|parameter)(?:\s+name="([^"]*)")?>(.*?)</(?:query|parameter)>`)

// parseMinimaxToolCalls 把 MiniMax 塞在 text content 里的 tool_call 标记还原掉，
// 返回清理后的可见文本 + 标准 OpenAI tool_calls 数组。
//
// 上游实际格式（response_format=json_schema + 提示里要求"调用某工具"时，实测自
// 南天门 communication_log id=203417 的真实响应）：
//
//	{json_args_1}]<]minimax[>[<tool_call>\n{json_args_2}]<]minimax[>[<tool_call>\n...{json_args_N}]<]minimax[>[<tool_call>\n# 最终可见文本
//
// 三个坑：
//  ① 上游【不发】闭标签 </tool_call>（旧 regex 要求成对出现 → 整段匹配失败）
//  ② 每段 JSON 后面跟一个游离的 ']'（不是合法 JSON 的结尾）
//  ③ 可能连着多个 JSON 段（模型多轮规划），下游 json.loads 会报 "Extra data"
//
// 处理：按分隔符切段 → 每段用 json.Decoder 解出第一个 JSON 值（容忍尾部 ']'）
// → 第一个 JSON 对象作为 content（下游要的就是单个参数对象），
// 其余 JSON 段丢弃，可见文本并入 content 之外不污染 JSON。
func parseMinimaxToolCalls(text string) (string, []map[string]interface{}) {
	if !strings.Contains(text, minimaxSep) && !minimaxToolOpenRe.MatchString(text) {
		return text, nil
	}
	var tcs []map[string]interface{}
	var visible []string
	firstJSON := ""
	callID := 0
	for _, seg := range minimaxSepRe.Split(text, -1) {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		// 剥掉开/闭标记（闭标记上游常不发）
		seg = minimaxToolCloseRe.ReplaceAllString(seg, "")
		seg = minimaxToolOpenRe.ReplaceAllString(seg, "")
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		// ②包裹式：<tool_call><invoke name="x"><query>..</query></invoke></tool_call>
		if got := minimaxInvokeToToolCalls(seg, &callID); len(got) > 0 {
			tcs = append(tcs, got...)
			continue
		}
		// 裸 JSON 段：用 Decoder 解第一个 JSON 值（容忍尾部游离的 ']'）
		if obj, ok := decodeFirstJSONObject(seg); ok {
			if firstJSON == "" {
				firstJSON = obj
			}
			continue
		}
		visible = append(visible, seg)
	}
	if firstJSON != "" {
		// 下游（hindsight 等）要 json.loads(content) 成功 → content 必须是单个 JSON 对象。
		return firstJSON, tcs
	}
	cleaned := strings.TrimSpace(strings.Join(visible, "\n"))
	return cleaned, tcs
}

// decodeFirstJSONObject 从一段文本里解出第一个 JSON 对象（容忍尾部多余字符如 ']'）。
func decodeFirstJSONObject(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "{") {
		return "", false
	}
	dec := json.NewDecoder(strings.NewReader(s))
	var v interface{}
	if err := dec.Decode(&v); err != nil {
		return "", false
	}
	m, ok := v.(map[string]interface{})
	if !ok {
		return "", false
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "", false
	}
	return string(b), true
}

// minimaxInvokeToToolCalls 解析 <invoke name="x"><query>..</query></invoke> 结构。
func minimaxInvokeToToolCalls(inner string, callID *int) []map[string]interface{} {
	var tcs []map[string]interface{}
	for _, inv := range invokeRe.FindAllStringSubmatch(inner, -1) {
		name := inv[1]
		body := inv[2]
		args := map[string]string{}
		for _, pm := range paramRe.FindAllStringSubmatch(body, -1) {
			key := "query"
			if pm[1] == "parameter" && pm[2] != "" {
				key = pm[2]
			}
			args[key] = strings.TrimSpace(pm[3])
		}
		*callID++
		tcs = append(tcs, map[string]interface{}{"id": fmt.Sprintf("minimax_%d", *callID), "type": "function", "function": map[string]string{"name": name, "arguments": jsonStr(args)}})
	}
	return tcs
}

func looksLikeJSONObject(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") && json.Valid([]byte(s))
}

// CleanMiniMaxOpenAIResponse 清理 MiniMax openai 兼容端点响应里塞在 content 中的
// 私有 tool_call 标记，并把参数对象还原到标准 tool_calls 字段。
// ponytail: v0.5.5 — 非 MiniMax provider 原样返回（零行为变化）。
func CleanMiniMaxOpenAIResponse(data map[string]interface{}, providerName string) map[string]interface{} {
	if !strings.Contains(strings.ToLower(providerName), "minimax") {
		return data
	}
	choices, _ := data["choices"].([]interface{})
	for _, ch := range choices {
		choice, _ := ch.(map[string]interface{})
		if choice == nil {
			continue
		}
		msg, _ := choice["message"].(map[string]interface{})
		if msg == nil {
			continue
		}
		content, _ := msg["content"].(string)
		if content == "" {
			continue
		}
		cleaned, tcs := parseMinimaxToolCalls(content)
		if cleaned == content && len(tcs) == 0 {
			continue
		}
		msg["content"] = cleaned
		if len(tcs) > 0 {
			msg["tool_calls"] = tcs
			if choice["finish_reason"] == "stop" {
				choice["finish_reason"] = "tool_calls"
			}
		}
	}
	return data
}

func jsonStr(v interface{}) string { b,_ := json.Marshal(v); return string(b) }
