package event

import (
	"fmt"
	"testing"
	"time"

	"github.com/sealdice/botgo/dto"
)

func TestParseAndHandleOfficialQQGroupNudge(t *testing.T) {
	appID := fmt.Sprintf("event-group-nudge-%d", time.Now().UnixNano())
	var parsed *dto.WSGroupMessageData
	RegisterHandlersByAppID(appID, GroupMessageEventHandler(func(_ *dto.WSPayload, data *dto.WSGroupMessageData) error {
		parsed = data
		return nil
	}))

	raw := []byte(fmt.Sprintf(`{
				"id":"EVENT_ID",
				"t":"GROUP_MESSAGE_CREATE",
				"d":{
					"id":"ROBOT1.0_NUDGE_MESSAGE_ID",
					"group_openid":"GROUP_OPENID",
					"message_type":104,
					"content":".r1d1",
					"nudge":{
						"from":{
							"id":"ROBOT1.0_NUDGE_SENDER_ID",
							"member_openid":"MEMBER_OPENID",
							"member_nickname":"戳人的群友",
							"is_you":false
						},
						"to":{
							"id":"ROBOT1.0_NUDGE_TARGET_ID",
							"member_openid":"BOT_MEMBER_OPENID",
							"member_nickname":"被戳的机器人",
							"is_you":true
						}
					}
				}
			}`))
	payload := &dto.WSPayload{
		WSPayloadBase: dto.WSPayloadBase{
			OPCode:  dto.WSDispatchEvent,
			Type:    dto.EventGroupMessageCreate,
			EventID: "EVENT_ID",
		},
		RawMessage: raw,
		Session:    &dto.Session{AppID: appID},
	}
	if err := ParseAndHandle(payload); err != nil {
		t.Fatalf("ParseAndHandle() error = %v", err)
	}
	if parsed == nil || parsed.MessageType != dto.MessageTypeNudge || parsed.Nudge == nil ||
		parsed.Nudge.From == nil || parsed.Nudge.To == nil {
		t.Fatalf("parsed group nudge = %#v", parsed)
	}
	if parsed.GroupOpenID != "GROUP_OPENID" ||
		parsed.Nudge.From.MemberOpenID != "MEMBER_OPENID" ||
		parsed.Nudge.From.MemberNickname != "戳人的群友" ||
		parsed.Nudge.From.IsYou ||
		parsed.Nudge.To.MemberOpenID != "BOT_MEMBER_OPENID" ||
		!parsed.Nudge.To.IsYou {
		t.Fatalf("parsed group nudge fields = %#v", parsed.Nudge)
	}
}

func TestParseAndHandleOfficialQQC2CNudge(t *testing.T) {
	appID := fmt.Sprintf("event-c2c-nudge-%d", time.Now().UnixNano())
	var parsed *dto.WSC2CMessageData
	RegisterHandlersByAppID(appID, C2CMessageEventHandler(func(_ *dto.WSPayload, data *dto.WSC2CMessageData) error {
		parsed = data
		return nil
	}))

	raw := []byte(fmt.Sprintf(`{
				"id":"EVENT_ID",
				"t":"C2C_MESSAGE_CREATE",
				"d":{
					"id":"ROBOT1.0_NUDGE_MESSAGE_ID",
					"message_type":104,
					"content":".r1d1",
					"nudge":{
						"from":{
							"id":"ROBOT1.0_NUDGE_SENDER_ID",
							"username":"小华",
							"user_openid":"USER_OPENID",
							"union_openid":"USER_UNION_OPENID"
						},
						"to":{
							"id":"BOT_OPENID",
							"username":"机器人123",
							"user_openid":"BOT_OPENID",
							"union_openid":"BOT_UNION_OPENID"
						},
						"action":"戳一戳"
					}
				}
			}`))
	payload := &dto.WSPayload{
		WSPayloadBase: dto.WSPayloadBase{
			OPCode:  dto.WSDispatchEvent,
			Type:    dto.EventC2CMessageCreate,
			EventID: "EVENT_ID",
		},
		RawMessage: raw,
		Session:    &dto.Session{AppID: appID},
	}
	if err := ParseAndHandle(payload); err != nil {
		t.Fatalf("ParseAndHandle() error = %v", err)
	}
	if parsed == nil || parsed.MessageType != dto.MessageTypeNudge || parsed.Nudge == nil ||
		parsed.Nudge.From == nil || parsed.Nudge.To == nil {
		t.Fatalf("parsed C2C nudge = %#v", parsed)
	}
	if parsed.Nudge.From.UserOpenID != "USER_OPENID" ||
		parsed.Nudge.From.Username != "小华" ||
		parsed.Nudge.From.UnionOpenID != "USER_UNION_OPENID" ||
		parsed.Nudge.To.UserOpenID != "BOT_OPENID" ||
		parsed.Nudge.To.Username != "机器人123" ||
		parsed.Nudge.Action != "戳一戳" {
		t.Fatalf("parsed C2C nudge fields = %#v", parsed.Nudge)
	}
}
