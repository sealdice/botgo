package dto

// MessageTypeNudge 是官方 QQ 戳一戳事件使用的消息类型。
// 戳一戳通过群聊或单聊消息事件下发，具体内容放在 nudge 字段中。
const MessageTypeNudge = 104

// NudgeUser 是官方 QQ 戳一戳事件的发送方或接收方。
// 群聊使用 member_openid、member_nickname、is_you；
// 单聊使用 user_openid、username，并用 action 描述动作。
type NudgeUser struct {
	ID             string `json:"id,omitempty"`
	Username       string `json:"username,omitempty"`
	UserOpenID     string `json:"user_openid,omitempty"`
	UnionOpenID    string `json:"union_openid,omitempty"`
	MemberOpenID   string `json:"member_openid,omitempty"`
	MemberNickname string `json:"member_nickname,omitempty"`
	IsYou          bool   `json:"is_you,omitempty"`
}

// MessageNudge 是官方 QQ 戳一戳事件的 nudge 字段。
type MessageNudge struct {
	From   *NudgeUser `json:"from,omitempty"`
	To     *NudgeUser `json:"to,omitempty"`
	Action string     `json:"action,omitempty"`
}
