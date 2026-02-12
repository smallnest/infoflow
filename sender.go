// Package infoflow 提供百度如流信息流 API 的客户端和服务端实现
package infoflow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Sender 消息发送器
type Sender struct {
	client  *http.Client // HTTP 客户端
	webhook string       // Webhook 地址
}

// NewSender 创建消息发送器
func NewSender(u string) *Sender {
	httpClient := &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        10,
			MaxIdleConnsPerHost: 10,
		},
		Timeout: 10 * time.Second,
	}

	return &Sender{
		client:  httpClient,
		webhook: u,
	}
}

// SendMsg2Group 发送消息到指定群组
func (s *Sender) SendMsg2Group(toID int64, messages ...any) error {
	return s.SendMsg([]int64{toID}, messages...)
}

// SendMsg 发送消息到指定接收者
func (s *Sender) SendMsg(toIDs []int64, messages ...any) error {
	var req Request
	if len(toIDs) > 0 {
		req.Message.Header.ToID = toIDs
	}
	req.Message.Body = messages

	data, err := json.Marshal(req)
	if err != nil {
		return err
	}

	r, err := http.NewRequest(http.MethodPost, s.webhook, bytes.NewReader(data))
	if err != nil {
		return err
	}

	r.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(r)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	sendResp := &Response{}
	if err = json.Unmarshal(respData, sendResp); err != nil {
		return err
	}

	if sendResp.ErrCode != 0 || len(sendResp.Data.Fail) > 0 {
		return fmt.Errorf("%s", respData)
	}

	return nil
}
