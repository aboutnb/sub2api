package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/qqbot"
)

type qqBotCheckin struct{ service *CheckinService }

func (p *qqBotCheckin) Preview(ctx context.Context, user int64) (qqbot.SiteCheckinPreview, error) {
	status, err := p.service.Status(ctx, user)
	if err != nil {
		return qqbot.SiteCheckinPreview{}, err
	}
	stateLabel := func(enabled bool) string {
		if enabled {
			return "已开启"
		}
		return "未开启"
	}
	return qqbot.SiteCheckinPreview{
		Eligible: status.Enabled && status.Eligible && (status.NormalEnabled || status.LuckyEnabled),
		Done:     status.CheckedInToday,
		Rule:     fmt.Sprintf("使用站内签到规则；普通签到：%s，运气签到：%s；共享每日一次（%s）；运气奖励可能为负，实际金额见站内记录。QQ 独立签到奖励不叠加。", stateLabel(status.NormalEnabled), stateLabel(status.LuckyEnabled), status.Timezone),
	}, nil
}

func (p *qqBotCheckin) Checkin(ctx context.Context, user int64, mode, app, member string) (string, error) {
	if p.service == nil || user <= 0 || app == "" || member == "" {
		return "签到服务暂不可用。", nil
	}
	source := fmt.Sprintf("qq-checkin:%x", sha256.Sum256([]byte(app+"\x00"+member)))
	record, fresh, err := p.service.checkIn(ctx, user, mode, CheckinIdentity{}, "", false, source)
	if err != nil {
		messages := map[string]string{
			"CHECKIN_DISABLED": "站内签到已关闭。", "CHECKIN_MODE_DISABLED": "站内未启用此签到方式。",
			"CHECKIN_NOT_ELIGIBLE": "当前账号不符合站内签到条件。", "CHECKIN_ACCOUNT_TOO_NEW": "账号注册时间未达到站内签到要求。",
			"CHECKIN_GRANT_RESTRICTED": "请先在站内充值，再进行签到。", "CHECKIN_NEGATIVE_BALANCE": "账号余额为负，暂不能签到。",
			"CHECKIN_SOURCE_LIMITED": "此 QQ 身份近期已为其他账号签到，请勿切换绑定重复领取。", "CHECKIN_RATE_LIMITED": "签到请求过于频繁，请稍后重试。",
		}
		if message := messages[infraerrors.Reason(err)]; message != "" {
			return message, nil
		}
		return "", err
	}
	label := "普通签到"
	if record.Mode == "lucky" {
		label = "运气签到"
	}
	prefix := "签到成功"
	if !fresh {
		prefix = "今日已签到，未重复发奖"
	}
	// QQ Markdown otherwise treats the two balance symbols as a math span.
	return strings.Join([]string{prefix + "（" + label + "）", fmt.Sprintf("本次余额变动：%+.2f \\$", record.RewardAmount), fmt.Sprintf("结算后余额：%.2f \\$", record.BalanceAfter), "站内与 QQ 共享每日一次签到，记录可在站内查看。"}, "\n"), nil
}
