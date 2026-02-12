package infoflow

// Robot 机器人，集成了发送和接收功能
type Robot struct {
	Sender   *Sender   // 消息发送器
	Receiver *Receiver // 消息接收器
}

// NewRobot 创建机器人
// webhook: 消息发送 Webhook 地址，从如流机器人的设置中获取
// addr: 消息接收服务监听地址，如 ":8080"，需要提供给在如流机器人都配置中
// token: 签名验证令牌，从如流机器人的设置中获取
// aesKey: 消息解密密钥， 从如流机器人的设置中获取
func NewRobot(webhook, addr, token, aesKey string) *Robot {
	return &Robot{
		Sender:   NewSender(webhook),
		Receiver: NewReceiver(addr, token, aesKey),
	}
}

// Run 启动机器人接收服务
func (r *Robot) Run() {
	r.Receiver.Run()
}

// AddHandler 添加命令处理器
func (r *Robot) AddHandler(cmd string, handler Handler) {
	r.Receiver.AddHandler(cmd, handler)
}

// RemoveHandler 移除命令处理器
func (r *Robot) RemoveHandler(cmd string) {
	r.Receiver.RemoveHandler(cmd)
}

// SetUnknownHandler 设置未知命令处理器
func (r *Robot) SetUnknownHandler(handler Handler) {
	r.Receiver.SetUnknownHandler(handler)
}
