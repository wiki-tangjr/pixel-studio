package app

import "testing"

func seedAffiliateUser(b *BusinessStateStore, id, invitedBy int64) {
	_ = b.stateStore.Update(func(state *RuntimeState) {
		state.AuthUsers = append(state.AuthUsers, AuthUserRecord{
			ID: id, Nickname: "u", Roles: []string{"user"}, Status: "active", InvitedBy: invitedBy,
		})
	})
}

func settledCommission(b *BusinessStateStore, userID int64) float64 {
	state, _ := b.stateStore.Load()
	total := 0.0
	for _, r := range state.AffiliateRecords {
		if r.UserID == userID && r.Status == "settled" {
			total += r.Commission
		}
	}
	return total
}

func invitedByOf(b *BusinessStateStore, userID int64) int64 {
	state, _ := b.stateStore.Load()
	for _, u := range state.AuthUsers {
		if u.ID == userID {
			return u.InvitedBy
		}
	}
	return -1
}

func TestInviteCodeRoundTrip(t *testing.T) {
	if got := resolveInviteCode(inviteCodeForUser(101)); got != 101 {
		t.Fatalf("round-trip want 101 got %d", got)
	}
	if resolveInviteCode("garbage") != 0 || resolveInviteCode("") != 0 || resolveInviteCode("PXabc") != 0 {
		t.Fatal("invalid codes must resolve to 0")
	}
	if inviteCodeForUser(0) != "" {
		t.Fatal("no code for invalid user")
	}
}

// 绑定推荐人：合法绑定；自荐/不存在/已绑定一律不生效（防改绑刷佣金）。
func TestBindReferrer(t *testing.T) {
	b := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	seedAffiliateUser(b, 1, 0)
	seedAffiliateUser(b, 2, 0)
	seedAffiliateUser(b, 3, 0)
	seedAffiliateUser(b, 4, 0)

	b.BindReferrer(2, inviteCodeForUser(1))
	if invitedByOf(b, 2) != 1 {
		t.Fatalf("user2 should be bound to 1, got %d", invitedByOf(b, 2))
	}
	// 已绑定不可改绑
	b.BindReferrer(2, inviteCodeForUser(3))
	if invitedByOf(b, 2) != 1 {
		t.Fatal("rebind must be ignored")
	}
	// 自荐忽略
	b.BindReferrer(3, inviteCodeForUser(3))
	if invitedByOf(b, 3) != 0 {
		t.Fatal("self-invite must be ignored")
	}
	// 不存在的推荐人忽略
	b.BindReferrer(4, inviteCodeForUser(9999))
	if invitedByOf(b, 4) != 0 {
		t.Fatal("nonexistent referrer must be ignored")
	}
}

// 佣金两级入账 + 幂等 + 关闭/无推荐人不返佣。用 2 的幂分数保证浮点精确。
func TestCreditReferralCommission(t *testing.T) {
	b := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	seedAffiliateUser(b, 1, 0) // L2 受益人
	seedAffiliateUser(b, 2, 1) // L1 受益人（被 1 邀请）
	seedAffiliateUser(b, 3, 2) // 付款人（被 2 邀请）
	settings := CommissionSettingsConfig{Enabled: true, Level1Rate: 0.25, Level2Rate: 0.125}

	order := RechargeOrderRecord{OrderNo: "O-1", UserID: 3, Amount: 80, Status: "paid"}
	b.CreditReferralCommission(order, settings)
	if settledCommission(b, 2) != 20 {
		t.Fatalf("L1 commission want 20 got %v", settledCommission(b, 2))
	}
	if settledCommission(b, 1) != 10 {
		t.Fatalf("L2 commission want 10 got %v", settledCommission(b, 1))
	}

	// 幂等：同订单再入账不重复
	b.CreditReferralCommission(order, settings)
	if settledCommission(b, 2) != 20 || settledCommission(b, 1) != 10 {
		t.Fatal("commission must be idempotent per order")
	}

	// 关闭返佣：无变化
	b.CreditReferralCommission(RechargeOrderRecord{OrderNo: "O-2", UserID: 3, Amount: 80}, CommissionSettingsConfig{Enabled: false, Level1Rate: 0.25})
	if settledCommission(b, 2) != 20 {
		t.Fatal("disabled commission must not credit")
	}

	// 无推荐人的付款人：不返佣
	seedAffiliateUser(b, 5, 0)
	b.CreditReferralCommission(RechargeOrderRecord{OrderNo: "O-3", UserID: 5, Amount: 80}, settings)
	if settledCommission(b, 2) != 20 {
		t.Fatal("payer without referrer must not generate commission")
	}
}

// 提现：强制可提现余额校验；已占用(未驳回)提现计入；驳回释放余额；金额/账户校验；他人无余额不可提。
func TestCreateWithdrawBalanceEnforced(t *testing.T) {
	b := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	seedAffiliateUser(b, 1, 0)
	seedAffiliateUser(b, 2, 1)
	seedAffiliateUser(b, 3, 2)
	settings := CommissionSettingsConfig{Enabled: true, Level1Rate: 0.25, Level2Rate: 0.125}
	b.CreditReferralCommission(RechargeOrderRecord{OrderNo: "O-1", UserID: 3, Amount: 80}, settings) // user2 +20, user1 +10

	// 超额拒绝
	if _, err := b.CreateWithdraw(2, CreateWithdrawRequest{Amount: 21, Account: "acc"}); err == nil {
		t.Fatal("withdraw over balance must be rejected")
	}
	// 12 通过
	w1, err := b.CreateWithdraw(2, CreateWithdrawRequest{Amount: 12, Account: "acc"})
	if err != nil {
		t.Fatalf("12 within balance should pass: %v", err)
	}
	// 已占用 12，剩 8；再提 9 拒绝（已占用计入，防双提）
	if _, err := b.CreateWithdraw(2, CreateWithdrawRequest{Amount: 9, Account: "acc"}); err == nil {
		t.Fatal("committed withdraw must count against balance")
	}
	// 8 通过（占满）
	if _, err := b.CreateWithdraw(2, CreateWithdrawRequest{Amount: 8, Account: "acc"}); err != nil {
		t.Fatalf("8 should pass: %v", err)
	}
	// 驳回 w1(12) → 释放 → 可再提 12
	if _, err := b.ReviewWithdraw(w1.ID, "reject", "admin", ""); err != nil {
		t.Fatalf("reject failed: %v", err)
	}
	if _, err := b.CreateWithdraw(2, CreateWithdrawRequest{Amount: 12, Account: "acc"}); err != nil {
		t.Fatalf("reject must free balance: %v", err)
	}
	// 金额/账户校验
	if _, err := b.CreateWithdraw(2, CreateWithdrawRequest{Amount: 0, Account: "acc"}); err == nil {
		t.Fatal("zero amount must be rejected")
	}
	// 他人(user3 无佣金)不可提现 → 越权/无余额拦截
	if _, err := b.CreateWithdraw(3, CreateWithdrawRequest{Amount: 1, Account: "acc"}); err == nil {
		t.Fatal("user without balance must not withdraw")
	}
}

// 退款回收佣金：被推荐人充值返佣后退款 → 佣金置 reversed，可提现余额归零，杜绝「充值→返佣→退款→提现」套利。
func TestRefundReversesCommission(t *testing.T) {
	b := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	seedAffiliateUser(b, 1, 0) // 推荐人
	seedAffiliateUser(b, 2, 1) // 付款人（被 1 邀请）
	settings := CommissionSettingsConfig{Enabled: true, Level1Rate: 0.25}

	// 付款人 2 创建并支付订单 → 推荐人 1 得佣金
	order := b.CreateRechargeOrder(2, CreateRechargeOrderRequest{ProviderID: "yipay", Amount: 80}, NormalizeBillingSettings(BillingSettingsConfig{}))
	if _, _, err := b.MarkRechargeOrderPaidWithCallback(order.OrderNo, "yipay", map[string]interface{}{"callback_mode": "real"}); err != nil {
		t.Fatalf("mark paid failed: %v", err)
	}
	b.CreditReferralCommission(RechargeOrderRecord{OrderNo: order.OrderNo, UserID: 2, Amount: 80, Status: "paid"}, settings)
	if settledCommission(b, 1) != 20 {
		t.Fatalf("referrer should have 20 settled before refund, got %v", settledCommission(b, 1))
	}

	// 退款该订单 → 佣金应被回收
	if _, found, err := b.AdjustRechargeOrder(order.OrderNo, "refunded", "误充值", "admin", ""); !found || err != nil {
		t.Fatalf("refund failed: found=%v err=%v", found, err)
	}
	if settledCommission(b, 1) != 0 {
		t.Fatalf("commission must be reversed after refund, got settled=%v", settledCommission(b, 1))
	}
	// 退款后推荐人不能再提现该笔佣金
	if _, err := b.CreateWithdraw(1, CreateWithdrawRequest{Amount: 20, Account: "acc"}); err == nil {
		t.Fatal("withdraw must be blocked after commission reversed by refund")
	}
}

// 审批状态机：approve→pay 合法；已打款不可驳回；未知操作/不存在拒绝。
func TestReviewWithdrawStateMachine(t *testing.T) {
	b := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	seedAffiliateUser(b, 1, 0)
	seedAffiliateUser(b, 2, 1)
	b.CreditReferralCommission(RechargeOrderRecord{OrderNo: "O-1", UserID: 2, Amount: 80, Status: "paid"}, CommissionSettingsConfig{Enabled: true, Level1Rate: 0.25})
	w, err := b.CreateWithdraw(1, CreateWithdrawRequest{Amount: 10, Account: "acc"})
	if err != nil {
		t.Fatalf("setup withdraw failed: %v", err)
	}

	if _, err := b.ReviewWithdraw(w.ID, "approve", "admin", ""); err != nil {
		t.Fatalf("approve should succeed: %v", err)
	}
	paid, err := b.ReviewWithdraw(w.ID, "pay", "admin", "")
	if err != nil || paid.Status != "paid" {
		t.Fatalf("pay should succeed: %v status=%s", err, paid.Status)
	}
	if _, err := b.ReviewWithdraw(w.ID, "reject", "admin", ""); err == nil {
		t.Fatal("paid withdraw must not be rejectable")
	}
	if _, err := b.ReviewWithdraw(w.ID, "frobnicate", "admin", ""); err == nil {
		t.Fatal("unknown action must error")
	}
	if _, err := b.ReviewWithdraw(99999, "approve", "admin", ""); err == nil {
		t.Fatal("nonexistent withdraw must error")
	}
}
