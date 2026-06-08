package app

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// 真实分销账本：邀请码 → 注册绑定推荐人 → 被推荐人充值给上级/上上级记佣金 → 可提现余额 → 提现校验扣减 → 后台审批出金。
//
// 可提现余额 = Σ(已结算佣金 settled) − Σ(未拒绝的提现 amount)。
// 所有写入都在 RuntimeStateStore.Update（进程内锁）内原子完成，单实例部署下天然防并发双花/双提现。

// inviteCodeForUser 为用户生成稳定确定性的邀请码（便于解析回推荐人ID；邀请码非机密）。
func inviteCodeForUser(userID int64) string {
	if userID <= 0 {
		return ""
	}
	return fmt.Sprintf("PX%06d", userID)
}

// resolveInviteCode 把邀请码解析回推荐人用户ID；非法返回 0。
func resolveInviteCode(code string) int64 {
	code = strings.ToUpper(strings.TrimSpace(code))
	if !strings.HasPrefix(code, "PX") {
		return 0
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(code, "PX"), 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

func affiliateInviteURL(code string) string {
	if code == "" {
		return ""
	}
	base := strings.TrimRight(strings.TrimSpace(envOr("WEB_PUBLIC_BASE_URL", "")), "/")
	return base + "/?invite=" + code
}

func nextAffiliateRecordID(items []AffiliateRecord) int64 {
	maxID := int64(0)
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func maskCommissionFromUser(u AuthUserRecord) string {
	if strings.TrimSpace(u.Nickname) != "" {
		return u.Nickname
	}
	return fmt.Sprintf("用户#%d", u.ID)
}

// BindReferrer 注册后绑定推荐人：邀请码合法、推荐人存在、非本人、且该用户尚未绑定过，才写入 InvitedBy（防改绑）。
//
// 无环保证：本函数仅在【注册时】被调用（auth_handlers register），且推荐人必须先于被推荐人存在。
// 因此推荐链按注册时间天然单向、不可能成环（A→B→A 需 A 在 B 之后再次绑定，而绑定只发生一次且在 A 注册时）。
// 若未来新增「注册后改绑/换推荐人」入口，必须在此补环路检测。
func (s *BusinessStateStore) BindReferrer(newUserID int64, inviteCode string) {
	referrerID := resolveInviteCode(inviteCode)
	if newUserID <= 0 || referrerID <= 0 || referrerID == newUserID {
		return
	}
	_ = s.stateStore.Update(func(state *RuntimeState) {
		referrerExists := false
		for i := range state.AuthUsers {
			if state.AuthUsers[i].ID == referrerID {
				referrerExists = true
				break
			}
		}
		if !referrerExists {
			return
		}
		for i := range state.AuthUsers {
			if state.AuthUsers[i].ID == newUserID {
				if state.AuthUsers[i].InvitedBy == 0 { // 仅首次绑定，杜绝改绑刷佣金
					state.AuthUsers[i].InvitedBy = referrerID
					state.AuthUsers[i].UpdatedAt = time.Now()
				}
				return
			}
		}
	})
}

// CreditReferralCommission 在被推荐人充值支付成功后，给其上级(L1)与上上级(L2)记佣金。
// 幂等：同一订单号只入账一次（按 AffiliateRecord.RefOrder 去重）。佣金基数为订单实付金额。
func (s *BusinessStateStore) CreditReferralCommission(order RechargeOrderRecord, settings CommissionSettingsConfig) {
	if !settings.Enabled || order.UserID <= 0 || order.Amount <= 0 || strings.TrimSpace(order.OrderNo) == "" {
		return
	}
	_ = s.stateStore.Update(func(state *RuntimeState) {
		// 幂等：该订单已记过佣金则跳过（防重复回调/重试重复返佣）。
		for _, rec := range state.AffiliateRecords {
			if rec.RefOrder == order.OrderNo {
				return
			}
		}
		userByID := func(id int64) (AuthUserRecord, bool) {
			for _, u := range state.AuthUsers {
				if u.ID == id {
					return u, true
				}
			}
			return AuthUserRecord{}, false
		}
		payer, ok := userByID(order.UserID)
		if !ok || payer.InvitedBy <= 0 {
			return
		}
		fromLabel := maskCommissionFromUser(payer)
		now := time.Now()
		add := func(beneficiary int64, level int, rate float64) {
			if beneficiary <= 0 || rate <= 0 {
				return
			}
			commission := scaleMoney(order.Amount, rate) // 定点：整数分运算，杜绝 30×0.12=3.5999 尾差
			if commission <= 0 {
				return
			}
			state.AffiliateRecords = append([]AffiliateRecord{{
				ID:         nextAffiliateRecordID(state.AffiliateRecords),
				UserID:     beneficiary,
				FromUser:   fromLabel,
				Level:      level,
				Basis:      "recharge",
				Amount:     order.Amount,
				Commission: commission,
				Status:     "settled",
				RefOrder:   order.OrderNo,
				CreatedAt:  now,
			}}, state.AffiliateRecords...)
		}
		l1 := payer.InvitedBy
		add(l1, 1, settings.Level1Rate)
		if l1Rec, ok := userByID(l1); ok && l1Rec.InvitedBy > 0 {
			add(l1Rec.InvitedBy, 2, settings.Level2Rate)
		}
	})
}

// ReviewWithdraw 后台审批提现状态机：approve(pending→approved)、pay(approved/pending→paid)、reject(非paid→rejected)。
// reject 自动“退款”：可提现余额按「未拒绝的提现」计算，置为 rejected 后该笔不再占用余额。
func (s *BusinessStateStore) ReviewWithdraw(id int64, action, actor, ip string) (WithdrawRecord, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	var result WithdrawRecord
	var bizErr error
	found := false
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for i := range state.Withdraws {
			if state.Withdraws[i].ID != id {
				continue
			}
			found = true
			cur := state.Withdraws[i].Status
			next := ""
			switch action {
			case "approve":
				if cur != "pending" {
					bizErr = fmt.Errorf("仅待审核(pending)提现可审批通过，当前为 %s", cur)
					return
				}
				next = "approved"
			case "pay":
				if cur != "approved" && cur != "pending" {
					bizErr = fmt.Errorf("仅已通过/待审核提现可标记打款，当前为 %s", cur)
					return
				}
				next = "paid"
			case "reject":
				if cur == "paid" {
					bizErr = fmt.Errorf("已打款的提现不能驳回")
					return
				}
				next = "rejected"
			default:
				bizErr = fmt.Errorf("未知操作: %s", action)
				return
			}
			state.Withdraws[i].Status = next
			result = state.Withdraws[i]
			if actor == "" {
				actor = "admin"
			}
			if ip == "" {
				ip = "127.0.0.1"
			}
			state.OperationLogs = append([]OperationLogRecord{{
				ID:        nextOperationLogID(state.OperationLogs),
				Actor:     actor,
				Action:    fmt.Sprintf("提现 #%d %s（%.2f）", id, next, result.Amount),
				Module:    "分销提现",
				IP:        ip,
				CreatedAt: time.Now(),
			}}, state.OperationLogs...)
			return
		}
	})
	if !found {
		return WithdrawRecord{}, fmt.Errorf("提现单不存在")
	}
	if bizErr != nil {
		return WithdrawRecord{}, bizErr
	}
	return result, nil
}
