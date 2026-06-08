package app

import (
	"math"
	"testing"
)

// TestScaleMoneyEliminatesCommissionDrift 锁定佣金精度：30 元 × 12% 必须精确为 3.60，而非 3.5999…。
func TestScaleMoneyEliminatesCommissionDrift(t *testing.T) {
	if got := scaleMoney(30, 0.12); got != 3.6 {
		t.Fatalf("scaleMoney(30, 0.12) = %v, want 3.6", got)
	}
	if got := scaleMoney(108, 0.04); got != 4.32 {
		t.Fatalf("scaleMoney(108, 0.04) = %v, want 4.32", got)
	}
}

// TestAddMoneyExactAccumulation 锁定累加无漂移：100 笔 3.60 必须精确为 360.00。
func TestAddMoneyExactAccumulation(t *testing.T) {
	if addMoney(0.1, 0.2) != 0.3 {
		t.Fatalf("addMoney(0.1, 0.2) = %v, want 0.3", addMoney(0.1, 0.2))
	}
	sum := 0.0
	for i := 0; i < 100; i++ {
		sum = addMoney(sum, scaleMoney(30, 0.12)) // 每笔 3.60
	}
	if yuanToFen(sum) != 36000 {
		t.Fatalf("Σ(100 × 3.60) = %v, want 360.00", sum)
	}
}

// TestWithdrawBoundaryNoEpsilon 锁定提现边界：0.04×3=0.12，提现 0.12 必须恰好放行（分级整数比较，无需 1e-6）。
func TestWithdrawBoundaryNoEpsilon(t *testing.T) {
	var settledFen int64
	for i := 0; i < 3; i++ {
		settledFen += yuanToFen(0.04)
	}
	if settledFen != 12 {
		t.Fatalf("Σ(3 × 0.04) = %d 分, want 12", settledFen)
	}
	if yuanToFen(0.12) > settledFen {
		t.Fatal("提现 0.12 被误判为超过可提现 0.12（边界回归）")
	}
}

// TestRoundMoneyKillsBinaryCruft 锁定规整：0.1+0.2 与 12.000000000001 都应规整为干净分值。
func TestRoundMoneyKillsBinaryCruft(t *testing.T) {
	if roundMoney(0.1+0.2) != 0.3 {
		t.Fatalf("roundMoney(0.1+0.2) = %v, want 0.3", roundMoney(0.1+0.2))
	}
	if math.Abs(roundMoney(12.000000000001)-12.0) > 1e-9 {
		t.Fatalf("roundMoney(12.000000000001) = %v, want 12.0", roundMoney(12.000000000001))
	}
}

// TestSubMoneyWithdrawable 锁定可提现差额：已结算 100.00 − 已占用 33.33 = 66.67，无尾差。
func TestSubMoneyWithdrawable(t *testing.T) {
	if got := subMoney(100, 33.33); got != 66.67 {
		t.Fatalf("subMoney(100, 33.33) = %v, want 66.67", got)
	}
}
