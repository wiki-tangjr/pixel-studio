package app

import (
	"crypto"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// 真实支付渠道异步回调处理。
//
// 与沙箱回调（buildSandboxPaymentCallbackEvidence，HMAC-SHA256）不同，真实渠道用各自的签名算法：
//   - 易支付/聚合支付(yipay)：表单参数 MD5 签名（最常见于国内独立站，复用现有 MerchantID(pid)+APIKey(商户密钥) 字段）。
//   - 支付宝(alipay)：RSA2(SHA256withRSA)，需支付宝公钥；
//   - 微信支付(wechat_pay) v3：RSA-SHA256 头签名 + AES-GCM 资源解密，需平台公钥与 APIv3 密钥。
// 后两者需要额外的「渠道公钥/平台证书」配置字段，当前先安全拒绝并提示运维（见 docs/26）。
//
// 所有成功入账都复用 MarkRechargeOrderPaidWithCallback（幂等状态机：已支付→直接成功，单次入账）。

// collectCallbackParams 收集回调的 query + 表单参数（真实渠道回调多为 x-www-form-urlencoded 或 query）。
func collectCallbackParams(c *gin.Context) map[string]string {
	params := map[string]string{}
	_ = c.Request.ParseForm()
	// 防参数洪水 DoS：正常支付回调参数 <20 个，超过 200 视为异常，返回空 map（后续验签必然失败而拒绝）。
	if len(c.Request.Form) > 200 {
		return params
	}
	for key, values := range c.Request.Form {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}
	return params
}

// yipaySign 计算易支付 MD5 签名：
// 取所有非空、且不为 sign/sign_type 的参数，按键名 ASCII 升序拼成 a=1&b=2&...，末尾直接拼接商户密钥后做 md5（小写十六进制）。
func yipaySign(params map[string]string, merchantKey string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "sign" || k == "sign_type" || strings.TrimSpace(v) == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	sum := md5.Sum([]byte(strings.Join(parts, "&") + merchantKey))
	return hex.EncodeToString(sum[:])
}

// verifyYipayCallback 校验易支付异步回调的签名与关键字段；返回 (是否通过, 失败原因)。
func verifyYipayCallback(params map[string]string, provider PaymentProviderConfig) (bool, string) {
	merchantKey := strings.TrimSpace(provider.APIKey)
	if merchantKey == "" {
		return false, "易支付商户密钥(配置中心 APIKey)未配置"
	}
	sign := strings.ToLower(strings.TrimSpace(params["sign"]))
	if sign == "" {
		return false, "回调缺少签名"
	}
	if !strings.EqualFold(strings.TrimSpace(params["trade_status"]), "TRADE_SUCCESS") {
		return false, "交易状态非成功: " + strings.TrimSpace(params["trade_status"])
	}
	expectPid := strings.TrimSpace(provider.MerchantID)
	if expectPid == "" {
		expectPid = strings.TrimSpace(provider.AppID)
	}
	// fail-closed：必须配置商户号，否则拒绝（避免未配置时跳过 pid 校验形成绕过）。
	if expectPid == "" {
		return false, "易支付商户号(配置中心 商户号/AppID)未配置"
	}
	if strings.TrimSpace(params["pid"]) != expectPid {
		return false, "商户号(pid)不匹配"
	}
	expected := yipaySign(params, merchantKey)
	if !hmac.Equal([]byte(sign), []byte(expected)) {
		return false, "签名校验失败"
	}
	return true, ""
}

// parseRSAPublicKey 解析渠道公钥：支持 PEM（-----BEGIN PUBLIC KEY-----）或裸 base64 DER；尝试 PKIX 再回退 PKCS1。
func parseRSAPublicKey(raw string) (*rsa.PublicKey, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("渠道公钥未配置")
	}
	// 防御超大公钥/证书导致的解析资源耗尽：正常 RSA4096 公钥 PEM 约 3KB、含扩展证书很少超 8KB，16KB 已留足余量。
	if len(raw) > 16384 {
		return nil, errors.New("渠道公钥/证书超长（最大 16KB）")
	}
	var der []byte
	if strings.Contains(raw, "-----BEGIN") {
		block, _ := pem.Decode([]byte(raw))
		if block == nil {
			return nil, errors.New("公钥 PEM 解析失败")
		}
		// 微信支付分发的是平台证书；支持直接传证书 PEM，从中取公钥。
		if strings.Contains(block.Type, "CERTIFICATE") {
			cert, err := x509.ParseCertificate(block.Bytes)
			if err != nil {
				return nil, fmt.Errorf("证书解析失败: %w", err)
			}
			if rsaPub, ok := cert.PublicKey.(*rsa.PublicKey); ok {
				return rsaPub, nil
			}
			return nil, errors.New("证书公钥不是 RSA 类型")
		}
		der = block.Bytes
	} else {
		// 裸 base64 DER（去掉可能的换行/空格）。
		cleaned := strings.NewReplacer("\n", "", "\r", "", " ", "").Replace(raw)
		decoded, err := base64.StdEncoding.DecodeString(cleaned)
		if err != nil {
			return nil, fmt.Errorf("公钥 base64 解析失败: %w", err)
		}
		der = decoded
	}
	if pub, err := x509.ParsePKIXPublicKey(der); err == nil {
		if rsaPub, ok := pub.(*rsa.PublicKey); ok {
			return rsaPub, nil
		}
		return nil, errors.New("公钥不是 RSA 类型")
	}
	if rsaPub, err := x509.ParsePKCS1PublicKey(der); err == nil {
		return rsaPub, nil
	}
	return nil, errors.New("无法解析渠道公钥（既非 PKIX 也非 PKCS1）")
}

// alipaySignContent 构造支付宝验签原文：排除 sign/sign_type 与空值，按键名升序拼成 k=v&k=v（值不编码）。
func alipaySignContent(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "sign" || k == "sign_type" || strings.TrimSpace(v) == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	return strings.Join(parts, "&")
}

// verifyAlipayCallback 校验支付宝异步通知（RSA2 / SHA256withRSA，用支付宝公钥验签）。
func verifyAlipayCallback(params map[string]string, provider PaymentProviderConfig) (bool, string) {
	pub, err := parseRSAPublicKey(provider.PublicKey)
	if err != nil {
		return false, "支付宝公钥(配置中心 public_key)无效: " + err.Error()
	}
	// sign_type 必传且必须为 RSA2：杜绝缺失被静默当作 RSA2 处理、以及向弱算法(RSA/SHA1)降级。
	signType := strings.ToUpper(strings.TrimSpace(params["sign_type"]))
	if signType != "RSA2" {
		return false, "支付宝回调 sign_type 必须为 RSA2，收到: " + signType
	}
	sign := strings.TrimSpace(params["sign"])
	if sign == "" {
		return false, "回调缺少签名"
	}
	status := strings.ToUpper(strings.TrimSpace(params["trade_status"]))
	if status != "TRADE_SUCCESS" && status != "TRADE_FINISHED" {
		return false, "交易状态非成功: " + status
	}
	// fail-closed：必须配置 AppID，否则拒绝。
	expectApp := strings.TrimSpace(provider.AppID)
	if expectApp == "" {
		return false, "支付宝 AppID(配置中心)未配置"
	}
	if strings.TrimSpace(params["app_id"]) != expectApp {
		return false, "app_id 不匹配"
	}
	sigBytes, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return false, "签名 base64 解析失败"
	}
	digest := sha256.Sum256([]byte(alipaySignContent(params)))
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, digest[:], sigBytes); err != nil {
		return false, "签名校验失败"
	}
	return true, ""
}

func firstNonEmptyStr(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func parsePaymentAmount(raw string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return 0
	}
	return v
}

func paymentAmountsEqual(a, b float64) bool {
	return math.Abs(a-b) < 0.01
}

// realPaymentAck 返回各渠道期望的回调应答体（收到后渠道才会停止重推）。
func realPaymentAck(providerID string) string {
	switch providerID {
	case "wechat_pay":
		return `{"code":"SUCCESS","message":"成功"}`
	default:
		// 易支付/支付宝异步通知都期望纯文本 success。
		return "success"
	}
}

// handleRealPaymentCallback 处理生产环境真实支付渠道的异步回调（验签 → 幂等入账 → 渠道应答）。
func handleRealPaymentCallback(c *gin.Context, config PublicSiteConfig, providerID string, repos *AppRepositories) {
	// 微信 v3 是 JSON 体 + 头部签名，需读原始体，单独处理（不能先 ParseForm 消费 body）。
	if providerID == "wechat_pay" {
		handleWechatV3Callback(c, config, repos)
		return
	}
	params := collectCallbackParams(c)
	orderNo := firstNonEmptyStr(params["out_trade_no"], params["order_no"], c.Query("out_trade_no"), c.Query("order_no"))
	if orderNo == "" {
		c.String(http.StatusBadRequest, "fail")
		return
	}
	order, found := repos.Business.FindRechargeOrder(orderNo)
	if !found {
		c.String(http.StatusNotFound, "fail")
		return
	}
	provider, ok := firstEnabledPaymentProvider(config, providerID)
	if !ok || provider.ID != order.ProviderID {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	meta := map[string]interface{}{
		"order_no":      orderNo,
		"provider_id":   provider.ID,
		"callback_mode": "real",
		"remote_ip":     c.ClientIP(),
	}
	if v := strings.TrimSpace(params["trade_no"]); v != "" {
		meta["channel_trade_no"] = v
	}
	channelAmountRaw := firstNonEmptyStr(params["money"], params["total_amount"])
	if channelAmountRaw != "" {
		meta["channel_amount"] = channelAmountRaw
	}

	verified := false
	reason := ""
	switch provider.ID {
	case "yipay":
		verified, reason = verifyYipayCallback(params, provider)
	case "alipay":
		verified, reason = verifyAlipayCallback(params, provider)
	default:
		// 支付宝(RSA2)/微信(v3)/Stripe 需额外的渠道公钥/平台证书配置，尚未接入真实验签——安全拒绝。
		reason = fmt.Sprintf("渠道 %s 的真实回调验签尚未接入（需补充渠道公钥/平台证书与对应验签）", provider.ID)
	}

	meta["signature_verified"] = verified

	if !verified {
		meta["reject_reason"] = reason
		repos.Business.RecordExternalServiceTest(ExternalServiceTestRecord{
			Service:  "payment",
			Action:   "real_callback",
			Status:   "blocked",
			Mode:     "production",
			Message:  "真实支付回调校验失败：" + reason,
			Actor:    "payment-callback",
			IP:       c.ClientIP(),
			Metadata: meta,
		})
		c.String(http.StatusBadRequest, "fail")
		return
	}

	// 防篡改：回调金额必须存在且与订单金额一致（yipay=money，alipay=total_amount）。金额缺失/非正一律拒绝（fail-closed）。
	money := parsePaymentAmount(channelAmountRaw)
	if money <= 0 || !paymentAmountsEqual(money, order.Amount) {
		if money <= 0 {
			meta["reject_reason"] = "回调缺少有效金额"
		} else {
			meta["reject_reason"] = fmt.Sprintf("回调金额(%.2f)与订单金额(%.2f)不一致", money, order.Amount)
		}
		repos.Business.RecordExternalServiceTest(ExternalServiceTestRecord{
			Service:  "payment",
			Action:   "real_callback",
			Status:   "blocked",
			Mode:     "production",
			Message:  "真实支付回调金额校验失败，已拒绝入账。",
			Actor:    "payment-callback",
			IP:       c.ClientIP(),
			Metadata: meta,
		})
		c.String(http.StatusBadRequest, "fail")
		return
	}

	// 单一赢家入账：跨进程抢占订单入账资格，防多实例 last-write-wins 双入账与回调重放（同一订单只入账一次）。
	claimed, claimErr := repos.StateStore.ClaimRechargeCallback(orderNo)
	if claimErr != nil {
		// 存储错误 → fail-closed，让渠道稍后重推，避免漏账。
		meta["reject_reason"] = "入账抢占存储错误：" + claimErr.Error()
		repos.Business.RecordExternalServiceTest(ExternalServiceTestRecord{
			Service: "payment", Action: "real_callback", Status: "blocked", Mode: "production",
			Message: "真实支付回调入账抢占失败（存储错误），已拒绝。", Actor: "payment-callback", IP: c.ClientIP(), Metadata: meta,
		})
		c.String(http.StatusServiceUnavailable, "fail")
		return
	}
	if !claimed {
		// 已被并发/先前回调抢占（重复回调或重放）：幂等处理，不重复入账、不刷审计日志。
		if existing, ok := repos.Business.FindRechargeOrder(orderNo); ok && existing.Status == "paid" {
			c.String(http.StatusOK, realPaymentAck(provider.ID))
			return
		}
		// 赢家仍在入账中（或已失败释放）：让渠道稍后重推。
		c.String(http.StatusServiceUnavailable, "fail")
		return
	}

	paidOrder, found, txErr := repos.Business.MarkRechargeOrderPaidWithCallback(orderNo, provider.ID, meta)
	if !found {
		repos.StateStore.ReleaseRechargeCallback(orderNo)
		c.String(http.StatusNotFound, "fail")
		return
	}
	if txErr != nil {
		// 订单状态机拒绝（如已关闭/已退款）。已支付的重复回调不会进入这里（幂等返回 nil）。
		repos.StateStore.ReleaseRechargeCallback(orderNo)
		meta["reject_reason"] = txErr.Error()
		repos.Business.RecordExternalServiceTest(ExternalServiceTestRecord{
			Service:  "payment",
			Action:   "real_callback",
			Status:   "blocked",
			Mode:     "production",
			Message:  "真实支付回调状态机拒绝：" + txErr.Error(),
			Actor:    "payment-callback",
			IP:       c.ClientIP(),
			Metadata: meta,
		})
		c.String(http.StatusConflict, "fail")
		return
	}

	meta["paid_status"] = paidOrder.Status
	repos.Business.RecordExternalServiceTest(ExternalServiceTestRecord{
		Service:  "payment",
		Action:   "real_callback",
		Status:   "ready",
		Mode:     "production",
		Message:  "真实支付回调验签通过并完成积分入账。",
		Actor:    "payment-callback",
		IP:       c.ClientIP(),
		Metadata: meta,
	})
	// 分销返佣：给付款人上级/上上级记佣金（幂等，按订单号去重）。
	repos.Business.CreditReferralCommission(paidOrder, config.OperationsSettings.Commission)
	// 订阅会员：若为订阅订单则开通/续期会员（幂等，非订阅订单自动跳过）。
	repos.Business.ActivateMembership(paidOrder, config.OperationsSettings.Membership)
	c.String(http.StatusOK, realPaymentAck(provider.ID))
}
