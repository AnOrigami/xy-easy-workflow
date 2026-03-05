package model

// 消息推送请求体
type MsgPushRequest struct {
	// 消息种类
	// sms: 短信平台消息 , black: 黑名单平台消息, email: 推送邮件, crm: crm平台消息(不通过组的形式，使用对多人发送)
	MsgCategory string `json:"msg_category" binding:"required"`
	// 消息级别, 分报警和一般级别的信息， 对于报警消息将才用红色字体显示
	// info:一般级别  warn：报警信息
	MsgPriority string `json:"msg_priority"`
	MsgTitle    string `json:"msg_title" binding:"required"`
	MsgContent  string `json:"msg_content" binding:"required"`

	EmailFrom string `json:"email_from"` // 邮件发送端地址，仅在 msg_category=email 有效
	EmailTo   string `json:"email_to"`   // 邮件接收端地址，多个地址间通过英文逗号分割，仅在 msg_category=email 有效

	// MsgFile  MsgFile  `json:"msg_file"`  // 黑名单平台消息
	NickName []string `json:"nick_name"` // 企微姓名，仅在 msg_category=crm 有效
}
