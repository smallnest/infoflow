package infoflow

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/smallnest/infoflow/aes"
)

// Handler 消息处理器函数类型
type Handler func(cmd string, fromUserID string, body Body, hiMsg HiMessage) error

// Receiver 消息接收器，用于接收和处理百度如流消息
type Receiver struct {
	addr   string // 监听地址
	token  string // 验证令牌
	aesKey string // AES 解密密钥

	mu             sync.RWMutex       // handlers 读写锁
	handlers       map[string]Handler // 命令处理器映射
	unknownHandler Handler            // 未知命令处理器
}

// NewReceiver 创建消息接收器
func NewReceiver(addr, token string, aesKey string) *Receiver {
	return &Receiver{
		addr:     addr,
		token:    token,
		aesKey:   aesKey,
		handlers: make(map[string]Handler),
	}
}

// Run 启动接收器服务
func (r *Receiver) Run() {
	http.HandleFunc("/msg", r.Msg)

	err := http.ListenAndServe(r.addr, nil)
	if err != nil {
		slog.Error("ListenAndServe failed", "addr", r.addr, "err", err)
	}
}

// checkSignature 验证请求签名
func (r *Receiver) checkSignature(req *http.Request) bool {
	query := req.URL.Query()
	signature := query.Get("signature")
	timestamp := query.Get("timestamp")
	rn := query.Get("rn")

	if signature == "" || timestamp == "" || rn == "" {
		slog.Warn("empty parameters", "signature", signature, "timestamp", timestamp, "rn", rn)
		return false
	}

	data := rn + timestamp + r.token
	checkSum := md5.Sum([]byte(data))
	sign := hex.EncodeToString(checkSum[:])
	if sign != signature {
		slog.Warn("signature mismatch", "signature", signature, "sign", sign)
		return false
	}

	return true
}

// AddHandler 添加命令处理器
func (r *Receiver) AddHandler(cmd string, handler Handler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[cmd] = handler
}

// RemoveHandler 移除命令处理器
func (r *Receiver) RemoveHandler(cmd string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.handlers, cmd)
}

// SetUnknownHandler 设置未知命令处理器
func (r *Receiver) SetUnknownHandler(handler Handler) {
	r.unknownHandler = handler
}

// VisitHandlers 遍历所有命令处理器
func (r *Receiver) VisitHandlers(fn func(name string, handler Handler) bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for k, v := range r.handlers {
		if !fn(k, v) {
			return
		}
	}
}

// GetHandler 获取指定命令的处理器
func (r *Receiver) GetHandler(name string) Handler {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.handlers[name]
}

// Msg 处理 HTTP 请求，验证签名并分发消息到对应的处理器
func (r *Receiver) Msg(w http.ResponseWriter, req *http.Request) {
	// 处理验证回显
	echostr := req.FormValue("echostr")
	if echostr != "" {
		w.Write([]byte(echostr))
		return
	}

	// 验证签名
	if !r.checkSignature(req) {
		return
	}

	// 读取请求体
	data, err := io.ReadAll(req.Body)
	req.Body.Close()
	if err != nil {
		return
	}

	// 解密消息
	msg, err := aes.Decrypt(r.aesKey, string(data))
	if err != nil {
		slog.Error("decrypt failed", "err", err)
		return
	}

	// 解析消息
	hiMsg := &HiMessage{}
	err = json.Unmarshal([]byte(msg), hiMsg)
	if err != nil {
		slog.Error("unmarshal failed", "msg", msg, "err", err)
		return
	}

	fromUserID := hiMsg.Message.Header.FromUserID
	for _, body := range hiMsg.Message.Body {
		switch body.Type {
		case "command":
			// 处理命令类型消息
			cmd := body.CommandName
			handler := r.GetHandler(cmd)
			if handler == nil {
				slog.Warn("unknown handler", "cmd", cmd)
				continue
			}
			err = handler(cmd, fromUserID, body, *hiMsg)
			if err != nil {
				slog.Error("handler failed", "cmd", cmd, "err", err)
			}
			return
		case "TEXT":
			// 处理文本类型消息，解析命令
			content := strings.TrimSpace(body.Content)
			if content == "" {
				return
			}

			items := strings.Fields(content)
			cmd := items[0]
			handler := r.GetHandler(cmd)
			if handler == nil {
				if r.unknownHandler == nil {
					slog.Warn("unknown handler", "cmd", cmd)
					continue
				}
				handler = r.unknownHandler
			}
			err = handler(cmd, fromUserID, body, *hiMsg)
			if err != nil {
				msgData, _ := json.Marshal(hiMsg)
				slog.Error("handler failed", "cmd", cmd, "err", err, "msg", msgData)
			}
			return
		}
	}
}
