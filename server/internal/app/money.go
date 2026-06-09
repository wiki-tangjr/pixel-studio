package app

import "math"

// 资金/金额定点运算：以「分」为最小单位做整数运算，杜绝二进制浮点累积尾差
// （如 30×0.12=3.5999…、Σ 出现 12.000000000001、提现卡 0.01 边界）。
// 设计：边界仍以「元」(float64) 进出，保持 JSON / 前端契约不变；
// 所有金额的乘率、累加、比较都应走这里，而不是裸 float 运算。

// yuanToFen 元 → 分（四舍五入到最近的分）。对 NaN/Inf 与超大入参做钳制，给资金根函数纵深防御，防 int64 溢出。
func yuanToFen(v float64) int64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	const maxYuan = 1e14 // 远超任何真实金额；超界即钳到边界，避免 v*100 溢出 int64
	if v > maxYuan {
		return int64(maxYuan * 100)
	}
	if v < -maxYuan {
		return int64(-maxYuan * 100)
	}
	return int64(math.Round(v * 100))
}

// fenToYuan 分 → 元。
func fenToYuan(f int64) float64 { return float64(f) / 100.0 }

// roundMoney 把金额规整到分，消除二进制浮点尾差（12.000000000001 → 12.00）。
func roundMoney(v float64) float64 { return fenToYuan(yuanToFen(v)) }

// scaleMoney 金额 × 系数（佣金=金额×费率、积分=金额×比率），先转分再乘、四舍五入回元。
func scaleMoney(amount, factor float64) float64 {
	return fenToYuan(int64(math.Round(float64(yuanToFen(amount)) * factor)))
}

// addMoney / subMoney 两金额加减（分级，无漂移）。
func addMoney(a, b float64) float64 { return fenToYuan(yuanToFen(a) + yuanToFen(b)) }
func subMoney(a, b float64) float64 { return fenToYuan(yuanToFen(a) - yuanToFen(b)) }

// moneyGTE 比较 a >= b（分级，免 1e-6 epsilon hack）。
func moneyGTE(a, b float64) bool { return yuanToFen(a) >= yuanToFen(b) }
