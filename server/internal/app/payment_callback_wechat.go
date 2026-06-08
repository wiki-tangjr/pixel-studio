package app

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// 微信支付 v3 异步回调：JSON 体 + 头部签名 + AES-256-GCM 资源加密。
// 验签用平台公钥/证书(provider.PublicKey)，解密用 APIv3 密钥(provider.APIKey，32 字节)。

type wechatV3Notification struct {
	ID        string `json:"id"`
	EventType string `json:"event_type"`
	Resource  struct {
		Algorithm      string `json:"algorithm"`
		Ciphertext     string `json:"ciphertext"`
		AssociatedData string `json:"associated_data"`
		Nonce          string `json:"nonce"`
		OriginalType   string `json:"original_type"`
	} `json:"resource"`
}

type wechatV3Transaction struct {
	OutTradeNo    string `json:"out_trade_no"`
	TransactionID string `json:"transaction_id"`
	TradeState    string `json:"trade_state"`
	Amount        struct {
		Total    int    `json:"total"` // 单位：分
		Currency string `json:"currency"`
	} `json:"amount"`
}

// verifyWechatV3Signature 用平台公钥验回调签名：待签名串 = timestamp\nnonce\nbody\n （RSA-SHA256 / PKCS1v15）。
func verifyWechatV3Signature(platformPub *rsa.PublicKey, timestamp, nonce, body, signatureB64 string) error {
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signatureB64))
	if err != nil {
		return errors.New("签名 base64 解析失败")
	}
	message := timestamp + "\n" + nonce + "\n" + body + "\n"
	digest := sha256.Sum256([]byte(message))
	return rsa.VerifyPKCS1v15(platformPub, crypto.SHA256, digest[:], sig)
}

// decryptWechatV3Resource 用 APIv3 密钥(32 字节) AES-256-GCM 解密回调资源。
func decryptWechatV3Resource(apiV3Key, ciphertextB64, nonce, associatedData string) ([]byte, error) {
	if len(apiV3Key) != 32 {
		return nil, fmt.Errorf("微信 APIv3 密钥必须为 32 字节，当前 %d", len(apiV3Key))
	}
	ciphertext, err := base64.StdEncoding.DecodeString(ciphertextB64)
	if err != nil {
		return nil, errors.New("密文 base64 解析失败")
	}
	block, err := aes.NewCipher([]byte(apiV3Key))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(nonce) != gcm.NonceSize() {
		return nil, fmt.Errorf("nonce 长度不符: %d", len(nonce))
	}
	plain, err := gcm.Open(nil, []byte(nonce), ciphertext, []byte(associatedData))
	if err != nil {
		return nil, errors.New("AES-GCM 解密失败（APIv3 密钥或数据不正确）")
	}
	return plain, nil
}

// handleWechatV3Callback 处理微信支付 v3 回调（读原始体 + 头签名验证 + 解密 + 幂等入账）。
func handleWechatV3Callback(c *gin.Context, config PublicSiteConfig, repos *AppRepositories) {
	provider, ok := firstEnabledPaymentProvider(config, "wechat_pay")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "微信支付渠道未启用"})
		return
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(c.Request.Body, 256<<10)) // 微信回调通常 <1KB，256KB 上限足够
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "读取回调体失败"})
		return
	}
	if len(bodyBytes) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "回调体为空"})
		return
	}
	body := string(bodyBytes)
	timestamp := strings.TrimSpace(c.GetHeader("Wechatpay-Timestamp"))
	nonce := strings.TrimSpace(c.GetHeader("Wechatpay-Nonce"))
	signature := c.GetHeader("Wechatpay-Signature")

	meta := map[string]interface{}{
		"provider_id":   "wechat_pay",
		"callback_mode": "real",
		"remote_ip":     c.ClientIP(),
		"wechat_serial": c.GetHeader("Wechatpay-Serial"),
	}
	fail := func(httpCode int, reason string) {
		meta["reject_reason"] = reason
		meta["signature_verified"] = false
		repos.Business.RecordExternalServiceTest(ExternalServiceTestRecord{
			Service: "payment", Action: "real_callback", Status: "blocked", Mode: "production",
			Message: "微信支付回调校验失败：" + reason, Actor: "payment-callback", IP: c.ClientIP(), Metadata: meta,
		})
		c.JSON(httpCode, gin.H{"code": "FAIL", "message": reason})
	}

	// 防重放：时间戳必须在 ±5 分钟内。
	ts, tsErr := strconv.ParseInt(timestamp, 10, 64)
	if tsErr != nil {
		fail(http.StatusBadRequest, "缺少有效时间戳")
		return
	}
	if delta := time.Now().Unix() - ts; delta > 300 || delta < -300 {
		fail(http.StatusBadRequest, "回调时间戳超出允许范围（防重放）")
		return
	}

	platformPub, err := parseRSAPublicKey(provider.PublicKey)
	if err != nil {
		fail(http.StatusBadRequest, "微信平台公钥/证书(public_key)无效: "+err.Error())
		return
	}
	if err := verifyWechatV3Signature(platformPub, timestamp, nonce, body, signature); err != nil {
		fail(http.StatusBadRequest, "签名校验失败")
		return
	}

	var notif wechatV3Notification
	if json.Unmarshal(bodyBytes, &notif) != nil {
		fail(http.StatusBadRequest, "回调体解析失败")
		return
	}
	// 纵深防御：微信支付成功通知的 associated_data 固定为 "transaction"，拒绝其它值（防密文移植/AD 混淆）。
	if ad := strings.TrimSpace(notif.Resource.AssociatedData); ad != "transaction" {
		fail(http.StatusBadRequest, "associated_data 非法（期望 transaction，收到: "+ad+"）")
		return
	}
	plain, err := decryptWechatV3Resource(strings.TrimSpace(provider.APIKey), notif.Resource.Ciphertext, notif.Resource.Nonce, notif.Resource.AssociatedData)
	if err != nil {
		fail(http.StatusBadRequest, err.Error())
		return
	}
	var tx wechatV3Transaction
	if json.Unmarshal(plain, &tx) != nil {
		fail(http.StatusBadRequest, "资源解密后解析失败")
		return
	}
	meta["channel_trade_no"] = tx.TransactionID
	meta["wechat_trade_state"] = tx.TradeState

	if !strings.EqualFold(tx.TradeState, "SUCCESS") {
		// 非成功事件：回 200 让微信停止重推，但不入账。
		meta["reject_reason"] = "交易状态非成功: " + tx.TradeState
		repos.Business.RecordExternalServiceTest(ExternalServiceTestRecord{
			Service: "payment", Action: "real_callback", Status: "blocked", Mode: "production",
			Message: "微信支付回调非成功状态，未入账。", Actor: "payment-callback", IP: c.ClientIP(), Metadata: meta,
		})
		c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "已接收"})
		return
	}
	orderNo := strings.TrimSpace(tx.OutTradeNo)
	if orderNo == "" {
		fail(http.StatusBadRequest, "缺少 out_trade_no")
		return
	}
	order, found := repos.Business.FindRechargeOrder(orderNo)
	if !found || order.ProviderID != "wechat_pay" {
		fail(http.StatusNotFound, "订单不存在或渠道不匹配")
		return
	}
	// 防篡改：微信金额单位为分，必须存在且与订单一致（fail-closed）。
	if tx.Amount.Total <= 0 {
		fail(http.StatusBadRequest, "回调缺少有效金额")
		return
	}
	if !paymentAmountsEqual(float64(tx.Amount.Total)/100.0, order.Amount) {
		fail(http.StatusBadRequest, fmt.Sprintf("回调金额(%.2f)与订单金额(%.2f)不一致", float64(tx.Amount.Total)/100.0, order.Amount))
		return
	}
	meta["order_no"] = orderNo
	meta["channel_amount"] = fmt.Sprintf("%.2f", float64(tx.Amount.Total)/100.0)
	meta["signature_verified"] = true

	// 单一赢家入账：跨进程抢占订单入账资格，防多实例双入账与回调重放（同一订单只入账一次，重放不刷审计）。
	claimed, claimErr := repos.StateStore.ClaimRechargeCallback(orderNo)
	if claimErr != nil {
		fail(http.StatusServiceUnavailable, "入账抢占存储错误："+claimErr.Error())
		return
	}
	if !claimed {
		if existing, ok := repos.Business.FindRechargeOrder(orderNo); ok && existing.Status == "paid" {
			c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "成功"})
			return
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": "FAIL", "message": "处理中，请稍后重试"})
		return
	}

	paidOrder, found, txErr := repos.Business.MarkRechargeOrderPaidWithCallback(orderNo, "wechat_pay", meta)
	if !found {
		repos.StateStore.ReleaseRechargeCallback(orderNo)
		fail(http.StatusNotFound, "订单不存在")
		return
	}
	if txErr != nil {
		repos.StateStore.ReleaseRechargeCallback(orderNo)
		fail(http.StatusConflict, txErr.Error())
		return
	}
	meta["paid_status"] = paidOrder.Status
	repos.Business.RecordExternalServiceTest(ExternalServiceTestRecord{
		Service: "payment", Action: "real_callback", Status: "ready", Mode: "production",
		Message: "微信支付回调验签解密通过并完成积分入账。", Actor: "payment-callback", IP: c.ClientIP(), Metadata: meta,
	})
	// 分销返佣：给付款人上级/上上级记佣金（幂等，按订单号去重）。
	repos.Business.CreditReferralCommission(paidOrder, config.OperationsSettings.Commission)
	// 订阅会员：若为订阅订单则开通/续期会员（幂等，非订阅订单自动跳过）。
	repos.Business.ActivateMembership(paidOrder, config.OperationsSettings.Membership)
	c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "成功"})
}
