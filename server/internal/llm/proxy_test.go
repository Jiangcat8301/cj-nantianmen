package llm

import (
	"encoding/json"
	"math"
	"testing"
)

func makeEmb(dim int, seed float64) []interface{} {
	emb := make([]interface{}, dim)
	for i := range emb {
		emb[i] = math.Sin(float64(i)*0.1+seed) * 0.5
	}
	return emb
}

// embFloats reads the embedding back as float64 regardless of whether the
// value is []interface{} (upstream JSON) or []float64 (after truncation).
func embFloats(t *testing.T, data []interface{}, i int) []float64 {
	t.Helper()
	e := data[i].(map[string]interface{})
	switch v := e["embedding"].(type) {
	case []interface{}:
		out := make([]float64, len(v))
		for j, x := range v {
			out[j] = x.(float64)
		}
		return out
	case []float64:
		return v
	default:
		t.Fatalf("embedding has unexpected type %T", e["embedding"])
		return nil
	}
}

func embNorm(v []float64) float64 {
	var sum float64
	for _, f := range v {
		sum += f * f
	}
	return math.Sqrt(sum)
}

// ponytail: v0.5.3 — MRL 截断中间层自检。
func TestTruncateEmbeddingDim(t *testing.T) {
	// target=0 → 不截断，保持上游原生维度
	data := []interface{}{map[string]interface{}{"embedding": makeEmb(2560, 1)}}
	if got := truncateEmbeddingDim(data, 0); got != 2560 {
		t.Fatalf("target=0: got dim %d, want 2560", got)
	}
	if len(embFloats(t, data, 0)) != 2560 {
		t.Fatalf("target=0: vector length changed")
	}

	// target=768 → 截断到 768
	data = []interface{}{map[string]interface{}{"embedding": makeEmb(2560, 1)}}
	if got := truncateEmbeddingDim(data, 768); got != 768 {
		t.Fatalf("target=768: got dim %d, want 768", got)
	}
	vec := embFloats(t, data, 0)
	if len(vec) != 768 {
		t.Fatalf("target=768: vector length %d, want 768", len(vec))
	}

	// 截断后必须重新 L2 归一化（上游是归一向量，切片后 norm<1）
	if n := embNorm(vec); math.Abs(n-1.0) > 1e-9 {
		t.Fatalf("target=768: norm %v, want 1.0 (must re-normalize)", n)
	}

	// target 大于上游维度 → 不截断
	data = []interface{}{map[string]interface{}{"embedding": makeEmb(768, 1)}}
	if got := truncateEmbeddingDim(data, 2048); got != 768 {
		t.Fatalf("target=2048 on 768-dim upstream: got %d, want 768", got)
	}

	// 多条向量都要被截断
	data = []interface{}{
		map[string]interface{}{"embedding": makeEmb(2560, 1)},
		map[string]interface{}{"embedding": makeEmb(2560, 2)},
	}
	if got := truncateEmbeddingDim(data, 768); got != 768 {
		t.Fatalf("multi: got dim %d, want 768", got)
	}
	for i := 0; i < 2; i++ {
		v := embFloats(t, data, i)
		if len(v) != 768 {
			t.Fatalf("multi[%d]: length %d, want 768", i, len(v))
		}
		if n := embNorm(v); math.Abs(n-1.0) > 1e-9 {
			t.Fatalf("multi[%d]: norm %v, want 1.0", i, n)
		}
	}

	// 序列化后下游拿到的就是 768 个 float（客户端看到的真实契约）
	data = []interface{}{map[string]interface{}{"embedding": makeEmb(2560, 1)}}
	truncateEmbeddingDim(data, 768)
	out, err := json.Marshal(map[string]interface{}{"data": data})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(decoded.Data) != 1 || len(decoded.Data[0].Embedding) != 768 {
		t.Fatalf("serialized embedding length %d, want 768", len(decoded.Data[0].Embedding))
	}
}
