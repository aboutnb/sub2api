package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/qqbot"
)

type qqLotteryBackend interface {
	Pools(context.Context, int64, bool) ([]LotteryPoolView, error)
	Draw(context.Context, int64, int64, string) (*LotteryDrawView, error)
}

type qqBotLottery struct{ service qqLotteryBackend }

func NewQQSiteLotteryProvider(s *LotteryService) qqbot.SiteLotteryProvider {
	return &qqBotLottery{service: s}
}

func (p *qqBotLottery) pool(ctx context.Context, uid, id int64) (*LotteryPoolView, error) {
	pools, err := p.service.Pools(ctx, uid, false)
	if err != nil {
		return nil, err
	}
	for i := range pools {
		if pools[i].ID == id {
			return &pools[i], nil
		}
	}
	return nil, infraerrors.NotFound("LOTTERY_POOL_NOT_FOUND", "站内抽奖已关闭或奖池不可用")
}

func (p *qqBotLottery) State(ctx context.Context, uid, id int64) (qqbot.LotteryState, error) {
	pool, err := p.pool(ctx, uid, id)
	if err != nil {
		return qqbot.LotteryState{}, err
	}
	return qqbot.LotteryState{UserID: uid, UsesSiteRules: true, Remaining: pool.Available}, nil
}

func (p *qqBotLottery) Info(ctx context.Context, uid, id int64, rules bool) (string, error) {
	pool, err := p.pool(ctx, uid, id)
	if err != nil {
		if infraerrors.Reason(err) == "LOTTERY_POOL_NOT_FOUND" {
			return "站内抽奖已关闭或奖池不可用。", nil
		}
		return "", err
	}
	text := fmt.Sprintf("站内抽奖：%s\n剩余抽奖次数：%d 次\n站内与 QQ 共享次数、库存和开奖记录。", pool.Name, pool.Available)
	if !pool.DrawEnabled {
		text += "\n此奖池暂停抽奖。"
	}
	if rules {
		mode := "累计充值"
		if pool.Mode == "single" {
			mode = "单笔充值"
		}
		text += fmt.Sprintf("\n%s门槛：\\$ %.2f\n每次消耗 1 次。", mode, pool.Threshold)
		if !pool.GrantEnabled {
			text += "\n此奖池已暂停充值赠送机会。"
		}
		for _, prize := range pool.Prizes {
			if prize.Available {
				text += fmt.Sprintf("\n%s（概率 %.2f%%）", prize.Name, prize.Probability*100)
			}
		}
	}
	return text, nil
}

func (p *qqBotLottery) Draw(ctx context.Context, uid, id int64, request string, count int) (string, error) {
	if request == "" || count < 1 || count > 10 {
		return "抽奖请求无效。", nil
	}
	lines := []string{"站内抽奖结果"}
	for i := 0; i < count; i++ {
		// Stable across webhook retries, independent of pool configuration changes.
		key := fmt.Sprintf("qq-lottery:%x:%d", sha256.Sum256([]byte(request)), i)
		draw, err := p.service.Draw(ctx, uid, id, key)
		if err != nil {
			messages := map[string]string{
				"LOTTERY_NO_TICKETS": "抽奖次数不足", "LOTTERY_DISABLED": "站内抽奖已关闭",
				"LOTTERY_PAUSED": "奖池已暂停", "LOTTERY_EMPTY": "奖品库存不足",
				"LOTTERY_POOL_NOT_FOUND": "奖池不可用", "LOTTERY_USER_INACTIVE": "账号不可用",
				"LOTTERY_KEY_REUSED": "该消息已在其他奖池结算，请查看站内开奖记录",
			}
			message := messages[infraerrors.Reason(err)]
			if message == "" {
				return "", err
			}
			lines = append(lines, fmt.Sprintf("第 %d 次停止：%s；已完成的抽奖保留。", i+1, message))
			break
		}
		line := fmt.Sprintf("%d. %v", i+1, draw.Prize["name"])
		switch draw.Prize["kind"] {
		case "balance":
			line += fmt.Sprintf("（余额 \\$ %v）", draw.Prize["amount"])
		case "subscription":
			line += fmt.Sprintf("（订阅：%v，%v 天）", draw.Prize["plan_name"], draw.Prize["validity_days"])
		case "text":
			line += "（领取内容请在站内开奖记录查看）"
		}
		lines = append(lines, line)
	}
	lines = append(lines, "两端共用抽奖次数；奖品和记录请在站内查看。")
	return strings.Join(lines, "\n"), nil
}
