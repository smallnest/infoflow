package infoflow

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"strings"
)

// Response API 响应结构
type Response struct {
	ErrCode int64  `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	Data    struct {
		Fail map[string]any `json:"fail"`
	} `json:"data"`
}

// Request API 请求结构
type Request struct {
	Message SenderMessage `json:"message"`
}

// SenderMessage 发送消息结构
type SenderMessage struct {
	Header SenderHeader `json:"header"`
	Body   []any        `json:"body"`
}

// SenderHeader 发送消息头部
type SenderHeader struct {
	ToID []int64 `json:"toid"` // 接收者 ID 列表
}

// TextBody 文本消息体
type TextBody struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

// CreateText 创建文本消息
func CreateText(content string) any {
	return TextBody{
		Type:    "TEXT",
		Content: content,
	}
}

// CreateTextf 创建格式化文本消息
func CreateTextf(format string, a ...any) any {
	content := fmt.Sprintf(format, a...)
	return CreateText(content)
}

// LinkBody 链接消息体
type LinkBody struct {
	Type string `json:"type"`
	Href string `json:"href"`
}

// CreateLink 创建链接消息
func CreateLink(href string) any {
	return LinkBody{
		Type: "LINK",
		Href: href,
	}
}

// AtBody @消息体
type AtBody struct {
	Atall     bool     `json:"atall"`
	AtUserIDs []string `json:"atuserids"`
	Type      string   `json:"type"`
}

// CreateAtAll 创建@所有人消息
func CreateAtAll() any {
	return AtBody{
		Type:  "AT",
		Atall: true,
	}
}

// CreateAtSome 创建@指定用户消息
func CreateAtSome(atUserIDs ...string) any {
	return AtBody{
		Type:      "AT",
		AtUserIDs: atUserIDs,
	}
}

// ImageBody 图片消息体
type ImageBody struct {
	Type    string `json:"type"`
	Content string `json:"content"` // Base64 编码的图片数据
}

// CreateImage 从 image.Image 创建图片消息
func CreateImage(img image.Image) (any, error) {
	buf := bytes.NewBuffer(nil)
	err := png.Encode(buf, img)
	if err != nil {
		return nil, err
	}
	return ImageBody{
		Type:    "IMAGE",
		Content: base64.StdEncoding.EncodeToString(buf.Bytes()),
	}, nil
}

// CreateImageFromURL 从 URL 创建图片消息
func CreateImageFromURL(u string) (any, error) {
	resp, err := http.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return ImageBody{
		Type:    "IMAGE",
		Content: base64.StdEncoding.EncodeToString(data),
	}, nil
}

// CreateImageFromFile 从文件创建图片消息
func CreateImageFromFile(f string) (any, error) {
	data, err := os.ReadFile(f)
	if err != nil {
		return nil, err
	}

	return ImageBody{
		Type:    "IMAGE",
		Content: base64.StdEncoding.EncodeToString(data),
	}, nil
}

// MarkdownBody Markdown 消息体
type MarkdownBody struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

// CreateMarkdown 创建 Markdown 消息
func CreateMarkdown(content string) any {
	return TextBody{
		Type:    "MD",
		Content: content,
	}
}

// MarkColor 设置文字颜色
func MarkColor(s, color string) string {
	return fmt.Sprintf("<font color=\"%s\">%s</font>", color, s)
}

// MarkRed 标记红色文字
func MarkRed(s string) string {
	return MarkColor(s, "red")
}

// MarkGreen 标记绿色文字
func MarkGreen(s string) string {
	return MarkColor(s, "green")
}

// MarkGray 标记灰色文字
func MarkGray(s string) string {
	return MarkColor(s, "gray")
}

// -------- 接收消息相关结构 --------

// HiMessage 百度如流消息结构
type HiMessage struct {
	AgentID   int64   `json:"agentid"`
	CorpID    string  `json:"corpid"`
	EventType string  `json:"eventtype"`
	GroupID   int64   `json:"groupid"`
	Message   Message `json:"message"`
	Time      int64   `json:"time"`
}

// AllContent 获取消息中的所有文本内容
func (m HiMessage) AllContent() string {
	var content string
	for _, body := range m.Message.Body {
		if body.Type == "command" {
			return body.CommandName
		}

		if len(body.Label) > 0 {
			content = content + " " + body.Label
			continue
		}
		content = content + " " + body.Content
	}
	content = strings.TrimSpace(content)

	return content
}

// Message 消息内容
type Message struct {
	Body   []Body `json:"body"`
	Header Header `json:"header"`
}

// Header 消息头部
type Header struct {
	At            At     `json:"at"`
	ClientMsgID   int64  `json:"clientmsgid"`
	ClientTime    int64  `json:"clienttime"`
	Compatible    string `json:"compatible"`
	Extra         string `json:"extra"`
	FromUserID    string `json:"fromuserid"`
	MessageID     int64  `json:"messageid"`
	MsgSeqID      string `json:"msgseqid"`
	MsgType       string `json:"msgtype"`
	OfflineNotify string `json:"offlinenotify"`
	ServerTime    int64  `json:"servertime"`
	ToID          int64  `json:"toid"`
	ToType        string `json:"totype"`
	UpdateTime    int64  `json:"updatetime"`
}

// At @信息
type At struct {
	AtRobotIDs []int64  `json:"atrobotids"`
	AtUserIDs  []string `json:"atuserids"`
}

// Body 消息体
type Body struct {
	Type        string `json:"type"`
	UserID      string `json:"userid"`
	Name        string `json:"name"`
	RobotID     int64  `json:"robotid"`
	Content     string `json:"content"`
	Label       string `json:"label"`
	CommandName string `json:"commandname"`
	DownloadURL string `json:"downloadurl"`
}
