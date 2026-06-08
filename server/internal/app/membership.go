package app

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// 订阅制会员体系：档位由后台配置(MembershipSettingsConfig)；用户订阅 → 复用支付链路 →
// 支付成功后 MarkRecharge 发放每周期积分 + ActivateMembership 开通/续期。
// 会员是否有效以 CurrentPeriodEnd 与当前时间比较为准（惰性过期，无需巡检）。与单购积分包并存。

// UserMembershipRecord 用户订阅会员状态（运行态）。
type UserMembershipRecord struct {
	UserID           int64     `json:"user_id"`
	TierID           string    `json:"tier_id"`
	StartedAt        time.Time `json:"started_at"`
	CurrentPeriodEnd time.Time `json:"current_period_end"`
	AppliedOrders    []string  `json:"applied_orders,omitempty"` // 已生效订阅订单号，作续期幂等键
	UpdatedAt        time.Time `json:"updated_at"`
}

// MembershipState 会员对外快照（含解析出的档位权益），供前端与 M2(水印)/M3(并发队列) 消费。
type MembershipState struct {
	Active             bool       `json:"active"`
	TierID             string     `json:"tier_id"`
	TierName           string     `json:"tier_name"`
	CurrentPeriodEnd   *time.Time `json:"current_period_end,omitempty"`
	WatermarkRemovable bool       `json:"watermark_removable"`
	ConcurrencyLimit   int        `json:"concurrency_limit"`
	QueuePriority      int        `json:"queue_priority"`
}

func cycleDuration(cycle string) time.Duration {
	if strings.EqualFold(strings.TrimSpace(cycle), "year") {
		return 365 * 24 * time.Hour
	}
	return 30 * 24 * time.Hour // 默认按月
}

func findMembershipTier(settings MembershipSettingsConfig, tierID string) (MembershipTierConfig, bool) {
	tierID = strings.TrimSpace(tierID)
	for _, t := range settings.Tiers {
		if t.ID == tierID {
			return t, true
		}
	}
	return MembershipTierConfig{}, false
}

// ListMembershipTiers 返回启用的会员档位（按 Sort 升序，前端展示用）。
func ListMembershipTiers(settings MembershipSettingsConfig) []MembershipTierConfig {
	out := make([]MembershipTierConfig, 0, len(settings.Tiers))
	for _, t := range settings.Tiers {
		if t.Enabled {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Sort < out[j].Sort })
	return out
}

// CreateSubscriptionOrder 创建订阅充值订单：金额=档位价(按周期)、积分=每周期额度，metadata 标记 kind/tier/cycle，复用支付回调入账。
func (s *BusinessStateStore) CreateSubscriptionOrder(userID int64, tierID, cycle, providerID string, settings MembershipSettingsConfig) (RechargeOrderRecord, error) {
	if userID <= 0 {
		return RechargeOrderRecord{}, fmt.Errorf("未登录")
	}
	if !settings.Enabled {
		return RechargeOrderRecord{}, fmt.Errorf("会员订阅未开放")
	}
	tier, ok := findMembershipTier(settings, tierID)
	if !ok || !tier.Enabled {
		return RechargeOrderRecord{}, fmt.Errorf("会员档位不存在或已下架")
	}
	cycle = strings.ToLower(strings.TrimSpace(cycle))
	if cycle != "year" {
		cycle = "month"
	}
	amount := tier.PriceMonthly
	if cycle == "year" {
		amount = tier.PriceYearly
	}
	if amount <= 0 {
		return RechargeOrderRecord{}, fmt.Errorf("该档位/周期价格未配置")
	}
	if strings.TrimSpace(providerID) == "" {
		providerID = "yipay"
	}
	var record RechargeOrderRecord
	_ = s.stateStore.Update(func(state *RuntimeState) {
		record = RechargeOrderRecord{
			ID:         state.RechargeOrderNextID,
			UserID:     userID,
			OrderNo:    fmt.Sprintf("LOCAL-SUB-%d-%d", userID, state.RechargeOrderNextID),
			ProviderID: providerID,
			Amount:     amount,
			Credits:    tier.CreditsPerCycle,
			Status:     "pending",
			PayURL:     "/billing",
			CreatedAt:  time.Now(),
			Metadata: map[string]interface{}{
				"kind":    "subscription",
				"tier_id": tier.ID,
				"cycle":   cycle,
			},
		}
		state.RechargeOrderNextID++
		state.RechargeOrders = append([]RechargeOrderRecord{record}, state.RechargeOrders...)
	})
	return record, nil
}

// ActivateMembership 订阅订单支付成功后开通/续期会员（幂等，按订单号）。
// 同档续期从「现有有效期末与现在的较晚者」起叠加一个周期；切换档位则从现在起算。
func (s *BusinessStateStore) ActivateMembership(order RechargeOrderRecord, settings MembershipSettingsConfig) {
	if order.UserID <= 0 || order.Metadata == nil {
		return
	}
	if kind, _ := order.Metadata["kind"].(string); kind != "subscription" {
		return
	}
	tierID, _ := order.Metadata["tier_id"].(string)
	cycle, _ := order.Metadata["cycle"].(string)
	tier, ok := findMembershipTier(settings, tierID)
	if !ok || !tier.Enabled {
		// 档位不存在或已下架（创建后、支付前被下架）：不开通会员，避免发放已废止档位的权益。
		// 积分已在 MarkRecharge 入账，用户至少获得对应积分。
		return
	}
	_ = s.stateStore.Update(func(state *RuntimeState) {
		now := time.Now()
		dur := cycleDuration(cycle)
		idx := -1
		for i := range state.UserMemberships {
			if state.UserMemberships[i].UserID == order.UserID {
				idx = i
				break
			}
		}
		if idx < 0 {
			state.UserMemberships = append(state.UserMemberships, UserMembershipRecord{
				UserID:           order.UserID,
				TierID:           tier.ID,
				StartedAt:        now,
				CurrentPeriodEnd: now.Add(dur),
				AppliedOrders:    []string{order.OrderNo},
				UpdatedAt:        now,
			})
			return
		}
		m := state.UserMemberships[idx]
		for _, o := range m.AppliedOrders { // 幂等：同订单不重复续期
			if o == order.OrderNo {
				return
			}
		}
		base := now
		if m.TierID == tier.ID && m.CurrentPeriodEnd.After(now) {
			base = m.CurrentPeriodEnd // 同档续期叠加
		}
		m.TierID = tier.ID
		m.CurrentPeriodEnd = base.Add(dur)
		m.AppliedOrders = append(m.AppliedOrders, order.OrderNo)
		if len(m.AppliedOrders) > 100 {
			m.AppliedOrders = m.AppliedOrders[len(m.AppliedOrders)-100:]
		}
		m.UpdatedAt = now
		state.UserMemberships[idx] = m
	})
}

// CurrentMembership 解析用户当前生效会员（惰性过期：CurrentPeriodEnd<=now 即回落免费态）。供前端与 M2/M3 消费。
func (s *BusinessStateStore) CurrentMembership(userID int64, settings MembershipSettingsConfig) MembershipState {
	free := MembershipState{Active: false, TierID: "", TierName: "免费用户"}
	if userID <= 0 {
		return free
	}
	state, err := s.stateStore.Load()
	if err != nil {
		return free
	}
	now := time.Now()
	for _, m := range state.UserMemberships {
		if m.UserID != userID {
			continue
		}
		if !m.CurrentPeriodEnd.After(now) {
			return free // 已过期
		}
		tier, ok := findMembershipTier(settings, m.TierID)
		if !ok {
			return free
		}
		end := m.CurrentPeriodEnd
		return MembershipState{
			Active:             true,
			TierID:             tier.ID,
			TierName:           tier.Name,
			CurrentPeriodEnd:   &end,
			WatermarkRemovable: tier.WatermarkRemovable,
			ConcurrencyLimit:   tier.ConcurrencyLimit,
			QueuePriority:      tier.QueuePriority,
		}
	}
	return free
}
