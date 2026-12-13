package translator

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrStreamBufferOverflow：服务器迟迟不发事件边界，拒绝继续缓冲（B22②）。
var ErrStreamBufferOverflow = errors.New("推理响应数据异常（SSE 事件缓冲超限）")

// ErrIncompleteOutput 表示不能确认生成结果完整，调用方须保留部分内容并避免标记完成。
var ErrIncompleteOutput = errors.New("模型输出未完整")

// ErrOutputTruncated 是确定达到生成长度上限的情形，不应原样自动重试。
var ErrOutputTruncated = fmt.Errorf("%w：达到生成长度上限", ErrIncompleteOutput)

func completionError(reason, text string) error {
	if reason == "length" {
		return ErrOutputTruncated
	}
	if reason != "stop" {
		return fmt.Errorf("%w：缺少正常结束原因（%q）", ErrIncompleteOutput, reason)
	}
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("%w：模型未返回译文", ErrIncompleteOutput)
	}
	return nil
}

// maxEventBuf 单条 SSE 事件上限 1MB；正常 data: 行远小于此。
const maxEventBuf = 1 << 20

// ============================================================================
// OpenAI 兼容 chat 客户端（llama-server /v1/chat/completions）
// ============================================================================

// ChatMessage 单条消息。
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest 请求体（01 文档 §7.2 + 官方脚本参数画像）。
type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	TopP        float64       `json:"top_p,omitempty"` // 0=省略
	TopK        int           `json:"top_k,omitempty"` // 0=省略（Nailong -1 需显式发送，见 MarshalJSON）
	MinP        float64       `json:"min_p,omitempty"`
	Seed        int           `json:"seed,omitempty"` // Nailong 42
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Stream      bool          `json:"stream"`
	// Nailong 终止符（llama-server OpenAI 扩展字段，冒烟验证 b11384 接受）
	StopTokenIDs []int `json:"stop_token_ids,omitempty"`
	// Qwen3.5 思考模式关闭（官方 chat_template_kwargs.enable_thinking=False）
	ChatTemplateKwargs map[string]any `json:"chat_template_kwargs,omitempty"`
	StreamOptions      *streamOptions `json:"stream_options,omitempty"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

// MarshalJSON 保证 top_k=-1 / top_p 显式发送（omitempty 会吞掉 -1? 不会吞 -1，
// 但 top_p=0 需要区分"未设置"；这里显式控制字段输出）。
func (r ChatRequest) MarshalJSON() ([]byte, error) {
	type alias ChatRequest
	m := map[string]any{
		"model":       r.Model,
		"messages":    r.Messages,
		"temperature": r.Temperature,
		"stream":      r.Stream,
	}
	if r.TopP > 0 {
		m["top_p"] = r.TopP
	}
	if r.TopK != 0 {
		m["top_k"] = r.TopK
	}
	if r.MinP != 0 {
		m["min_p"] = r.MinP
	}
	if r.Seed != 0 {
		m["seed"] = r.Seed
	}
	if r.MaxTokens > 0 {
		m["max_tokens"] = r.MaxTokens
	}
	if len(r.StopTokenIDs) > 0 {
		m["stop_token_ids"] = r.StopTokenIDs
	}
	if r.ChatTemplateKwargs != nil {
		m["chat_template_kwargs"] = r.ChatTemplateKwargs
	}
	if r.StreamOptions != nil {
		m["stream_options"] = r.StreamOptions
	}
	return json.Marshal(m)
}

// chatChunk SSE 流式 chunk 解析结构。
type chatChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// chatClient 面向单个 llama-server 端点。
type chatClient struct {
	baseURL string
	http    *http.Client
}

func newChatClient(baseURL string) *chatClient {
	// 某些 llama-server 构建在流式响应结束后关闭连接。每次请求使用独立连接，
	// 避免下一次 POST 复用正在关闭的空闲连接而得到 EOF。
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true
	return &chatClient{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 0, Transport: transport}, // 流式不限时；取消靠 ctx
	}
}

// Chat 非流式请求（字幕队列逐条使用，02 文档 §11.4）。
func (c *chatClient) Chat(ctx context.Context, req ChatRequest) (string, int, error) {
	req.Stream = false
	body, err := json.Marshal(req)
	if err != nil {
		return "", 0, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", 0, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", 0, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	var cr chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return "", 0, err
	}
	if len(cr.Choices) == 0 {
		return "", 0, fmt.Errorf("无 choices 返回")
	}
	tokens := 0
	if cr.Usage != nil {
		tokens = cr.Usage.CompletionTokens
	}
	text := stripThink(cr.Choices[0].Message.Content)
	return text, tokens, completionError(cr.Choices[0].FinishReason, text)
}

// ChatStream 流式请求（SSE）。onDelta 回调增量文本；返回（全文, 完成token数, 首token延迟, tokens/s, err）。
//
// SSE 解析按字节缓冲到完整事件（\n\n 边界）再 UTF-8 解码（02 文档 §7：
// 多字节 token 会被拆分，禁止按行直切）。
func (c *chatClient) ChatStream(ctx context.Context, req ChatRequest, onDelta func(string)) (result StreamResult, err error) {
	req.Stream = true
	req.StreamOptions = &streamOptions{IncludeUsage: true}
	body, err := json.Marshal(req)
	if err != nil {
		return result, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return result, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	start := time.Now()
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return result, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	var full strings.Builder
	var textBytes bytes.Buffer
	reader := bufio.NewReaderSize(resp.Body, 64<<10)
	var eventBuf bytes.Buffer
	firstToken := time.Duration(0)
	tokenCount := 0
	finishReason := ""
	sawDone := false

	flushEvent := func(raw []byte) error {
		// raw 为一个完整 SSE 事件字节（去掉结尾 \n\n）
		line := strings.TrimSpace(string(raw))
		if line == "" || strings.HasPrefix(line, ":") {
			return nil
		}
		if !strings.HasPrefix(line, "data:") {
			return nil
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "[DONE]" {
			sawDone = true
			return io.EOF
		}
		if !utf8.ValidString(payload) {
			return fmt.Errorf("%w：响应包含无效 UTF-8", ErrIncompleteOutput)
		}
		var chunk chatChunk
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			return fmt.Errorf("%w：响应数据无法解析", ErrIncompleteOutput)
		}
		if chunk.Usage != nil && chunk.Usage.CompletionTokens > 0 {
			result.CompletionTokens = chunk.Usage.CompletionTokens
		}
		if len(chunk.Choices) > 0 {
			if chunk.Choices[0].FinishReason != nil {
				finishReason = *chunk.Choices[0].FinishReason
			}
			delta := chunk.Choices[0].Delta.Content
			if delta != "" {
				if firstToken == 0 {
					firstToken = time.Since(start)
				}
				textBytes.WriteString(delta) // 字节级缓冲（多字节安全）
				full.WriteString(delta)
				tokenCount++
				if onDelta != nil {
					onDelta(delta)
				}
			}
		}
		return nil
	}

	for {
		chunk, err := reader.ReadByte()
		if err != nil {
			if err == io.EOF {
				if eventBuf.Len() > 0 {
					if ferr := flushEvent(eventBuf.Bytes()); ferr != nil && ferr != io.EOF {
						finalizeStream(&result, full.String(), firstToken, tokenCount, start)
						return result, ferr
					}
				}
				break
			}
			// 取消/读错误：已流式文本必须保留（旧实现在此丢失全部输出，B22①）
			finalizeStream(&result, full.String(), firstToken, tokenCount, start)
			return result, err
		}
		eventBuf.WriteByte(chunk)
		if eventBuf.Len() > maxEventBuf {
			// 服务器迟迟不发事件边界：拒绝继续缓冲，已收到的部分仍返回（B22②）
			finalizeStream(&result, full.String(), firstToken, tokenCount, start)
			return result, fmt.Errorf("%w：超过 %d 字节", ErrStreamBufferOverflow, maxEventBuf)
		}
		// 事件边界：空行。兼容 "\n\n" 与 "\r\n\r\n"；逐 data: 行刷新亦是安全的
		//（llama-server 单行 JSON；字节缓冲保证多字节 token 不被拆分）。
		b := eventBuf.Bytes()
		if chunk == '\n' && len(b) >= 2 {
			prev := b[len(b)-2]
			if prev == '\n' || prev == '\r' {
				data := b[:len(b)-2]
				eventBuf.Reset()
				if ferr := flushEvent(data); ferr != nil {
					if ferr == io.EOF {
						break
					}
					finalizeStream(&result, full.String(), firstToken, tokenCount, start)
					return result, ferr
				}
			}
		}
	}

	finalizeStream(&result, full.String(), firstToken, tokenCount, start)
	if finishReason == "length" {
		return result, ErrOutputTruncated
	}
	if !sawDone {
		return result, fmt.Errorf("%w：响应流未正常结束", ErrIncompleteOutput)
	}
	return result, completionError(finishReason, result.Text)
}

// finalizeStream 统一固化统计，供正常/取消/溢出三个返回点复用。
// 调用前 result.CompletionTokens 应已由 flushEvent 的 usage chunk 写入；
// 为 0 时回落为实际产出的 tokenCount。
func finalizeStream(r *StreamResult, full string, firstToken time.Duration, tokenCount int, start time.Time) {
	r.Text = stripThink(full)
	r.FirstTokenLatency = firstToken
	r.Chunks = tokenCount
	if r.CompletionTokens == 0 {
		r.CompletionTokens = tokenCount
	}
	if firstToken > 0 && r.CompletionTokens > 1 {
		elapsed := time.Since(start) - firstToken
		if elapsed > 0 {
			r.TokensPerSec = float64(r.CompletionTokens) / elapsed.Seconds()
		}
	}
}

// StreamResult 流式结果统计。
type StreamResult struct {
	Text              string
	CompletionTokens  int
	Chunks            int
	FirstTokenLatency time.Duration
	TokensPerSec      float64
}

// stripThink 官方 strip_think 安全网：丢弃 <think>…</think> 块。
func stripThink(text string) string {
	if idx := strings.Index(text, "</think>"); idx >= 0 {
		text = text[idx+len("</think>"):]
	}
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "<think>")
	return strings.TrimSpace(text)
}
