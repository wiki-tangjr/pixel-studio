package app

import (
	"testing"
	"time"
)

func testMembershipSettings() MembershipSettingsConfig {
	return MembershipSettingsConfig{
		Enabled: true,
		Tiers: []MembershipTierConfig{
			{ID: "basic", Name: "基础", Sort: 1, PriceMonthly: 39, PriceYearly: 399, CreditsPerCycle: 300, WatermarkRemovable: false, ConcurrencyLimit: 2, QueuePriority: 1, Enabled: true},
			{ID: "pro", Name: "专业", Sort: 2, PriceMonthly: 99, CreditsPerCycle: 1000, WatermarkRemovable: true, ConcurrencyLimit: 4, QueuePriority: 5, Enabled: true},
			{ID: "off", Name: "下架", Sort: 3, PriceMonthly: 9, Enabled: false},
		},
	}
}

func TestCreateSubscriptionOrder(t *testing.T) {
	b := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	s := testMembershipSettings()

	o, err := b.CreateSubscriptionOrder(1, "pro", "month", "yipay", s)
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}
	if o.Amount != 99 || o.Credits != 1000 {
		t.Fatalf("order amount/credits wrong: %v/%v", o.Amount, o.Credits)
	}
	if k, _ := o.Metadata["kind"].(string); k != "subscription" {
		t.Fatal("kind must be subscription")
	}
	if o.Metadata["tier_id"] != "pro" || o.Metadata["cycle"] != "month" {
		t.Fatal("metadata tier/cycle wrong")
	}
	// 年付价
	oy, _ := b.CreateSubscriptionOrder(1, "basic", "year", "yipay", s)
	if oy.Amount != 399 {
		t.Fatalf("yearly price wrong: %v", oy.Amount)
	}
	// 下架/不存在/未登录/会员关闭 均拒绝
	if _, err := b.CreateSubscriptionOrder(1, "off", "month", "", s); err == nil {
		t.Fatal("disabled tier must be rejected")
	}
	if _, err := b.CreateSubscriptionOrder(1, "ghost", "month", "", s); err == nil {
		t.Fatal("missing tier must be rejected")
	}
	if _, err := b.CreateSubscriptionOrder(0, "pro", "month", "", s); err == nil {
		t.Fatal("guest must be rejected")
	}
	if _, err := b.CreateSubscriptionOrder(1, "pro", "month", "", MembershipSettingsConfig{Enabled: false}); err == nil {
		t.Fatal("disabled membership must be rejected")
	}
}

func TestActivateAndCurrentMembership(t *testing.T) {
	b := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	s := testMembershipSettings()

	if m := b.CurrentMembership(1, s); m.Active {
		t.Fatal("no membership should be inactive (free)")
	}

	order := RechargeOrderRecord{OrderNo: "SUB-1", UserID: 1, Amount: 99, Credits: 1000,
		Metadata: map[string]interface{}{"kind": "subscription", "tier_id": "pro", "cycle": "month"}}
	b.ActivateMembership(order, s)
	m := b.CurrentMembership(1, s)
	if !m.Active || m.TierID != "pro" || !m.WatermarkRemovable || m.ConcurrencyLimit != 4 || m.QueuePriority != 5 {
		t.Fatalf("activated membership wrong: %+v", m)
	}
	if m.CurrentPeriodEnd == nil {
		t.Fatal("active membership must have period end")
	}
	end1 := *m.CurrentPeriodEnd

	// 幂等：同订单不延期
	b.ActivateMembership(order, s)
	if got := *b.CurrentMembership(1, s).CurrentPeriodEnd; !got.Equal(end1) {
		t.Fatal("same order must not extend (idempotent)")
	}

	// 新订单续期：延长有效期
	order2 := order
	order2.OrderNo = "SUB-2"
	b.ActivateMembership(order2, s)
	if got := *b.CurrentMembership(1, s).CurrentPeriodEnd; !got.After(end1) {
		t.Fatal("new order should extend period")
	}

	// 非订阅订单跳过，不影响会员
	b.ActivateMembership(RechargeOrderRecord{OrderNo: "R-1", UserID: 1, Metadata: map[string]interface{}{"kind": "recharge"}}, s)
	if b.CurrentMembership(1, s).TierID != "pro" {
		t.Fatal("recharge order must not change membership")
	}
}

// 安全审整改：创建后被下架的档位，支付回调不得开通会员（防拿到已废止档位权益）。
func TestActivateMembershipRejectsDisabledTier(t *testing.T) {
	b := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	s := MembershipSettingsConfig{Enabled: true, Tiers: []MembershipTierConfig{
		{ID: "gone", Name: "已下架", PriceMonthly: 99, CreditsPerCycle: 1000, Enabled: false},
	}}
	order := RechargeOrderRecord{OrderNo: "SUB-X", UserID: 1, Metadata: map[string]interface{}{"kind": "subscription", "tier_id": "gone", "cycle": "month"}}
	b.ActivateMembership(order, s)
	if b.CurrentMembership(1, s).Active {
		t.Fatal("disabled tier order must not activate membership")
	}
}

func TestMembershipLazyExpiry(t *testing.T) {
	b := NewBusinessStateStore(newIsolatedRuntimeStore(t))
	s := testMembershipSettings()
	_ = b.stateStore.Update(func(state *RuntimeState) {
		state.UserMemberships = append(state.UserMemberships, UserMembershipRecord{
			UserID: 1, TierID: "pro", CurrentPeriodEnd: time.Now().Add(-time.Hour),
		})
	})
	if m := b.CurrentMembership(1, s); m.Active {
		t.Fatal("expired membership must be inactive (lazy expiry)")
	}
}
