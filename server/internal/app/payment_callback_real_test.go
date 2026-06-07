package app

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"testing"
)

// 用商户密钥按易支付规则给参数签名（测试辅助，复用被测的 yipaySign）。
func signedYipayParams(key string, params map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range params {
		out[k] = v
	}
	out["sign"] = yipaySign(params, key)
	out["sign_type"] = "MD5"
	return out
}

func TestVerifyYipayCallbackSuccess(t *testing.T) {
	provider := PaymentProviderConfig{ID: "yipay", MerchantID: "1001", APIKey: "test-merchant-key"}
	params := signedYipayParams("test-merchant-key", map[string]string{
		"pid":          "1001",
		"trade_no":     "2024X9",
		"out_trade_no": "ORD-1",
		"type":         "alipay",
		"name":         "充值",
		"money":        "9.90",
		"trade_status": "TRADE_SUCCESS",
	})
	ok, reason := verifyYipayCallback(params, provider)
	if !ok {
		t.Fatalf("valid yipay callback should verify, reason=%q", reason)
	}
}

func TestVerifyYipayCallbackRejectsTamper(t *testing.T) {
	provider := PaymentProviderConfig{ID: "yipay", MerchantID: "1001", APIKey: "test-merchant-key"}
	params := signedYipayParams("test-merchant-key", map[string]string{
		"pid": "1001", "out_trade_no": "ORD-1", "money": "9.90", "trade_status": "TRADE_SUCCESS",
	})
	// 篡改金额而不重算签名 → 必须拒绝
	params["money"] = "0.01"
	if ok, _ := verifyYipayCallback(params, provider); ok {
		t.Fatal("tampered amount must fail signature verification")
	}
}

func TestVerifyYipayCallbackRejectsWrongKey(t *testing.T) {
	provider := PaymentProviderConfig{ID: "yipay", MerchantID: "1001", APIKey: "real-key"}
	params := signedYipayParams("attacker-key", map[string]string{
		"pid": "1001", "out_trade_no": "ORD-1", "money": "9.90", "trade_status": "TRADE_SUCCESS",
	})
	if ok, _ := verifyYipayCallback(params, provider); ok {
		t.Fatal("signature signed with a different key must fail")
	}
}

func TestVerifyYipayCallbackRejectsNonSuccessAndMismatch(t *testing.T) {
	provider := PaymentProviderConfig{ID: "yipay", MerchantID: "1001", APIKey: "k"}
	// 交易状态非成功
	p1 := signedYipayParams("k", map[string]string{"pid": "1001", "out_trade_no": "O", "trade_status": "WAIT_BUYER_PAY"})
	if ok, _ := verifyYipayCallback(p1, provider); ok {
		t.Fatal("non-success trade_status must be rejected")
	}
	// 商户号不匹配
	p2 := signedYipayParams("k", map[string]string{"pid": "9999", "out_trade_no": "O", "trade_status": "TRADE_SUCCESS"})
	if ok, _ := verifyYipayCallback(p2, provider); ok {
		t.Fatal("mismatched pid must be rejected")
	}
	// 缺密钥
	p3 := signedYipayParams("k", map[string]string{"pid": "1001", "out_trade_no": "O", "trade_status": "TRADE_SUCCESS"})
	if ok, _ := verifyYipayCallback(p3, PaymentProviderConfig{ID: "yipay", MerchantID: "1001"}); ok {
		t.Fatal("missing merchant key must be rejected")
	}
}

func TestVerifyAlipayCallbackSuccessAndTamper(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	der, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	provider := PaymentProviderConfig{ID: "alipay", AppID: "2021000000", PublicKey: base64.StdEncoding.EncodeToString(der)}

	params := map[string]string{
		"app_id":       "2021000000",
		"out_trade_no": "ORD-9",
		"trade_no":     "ALI-1",
		"trade_status": "TRADE_SUCCESS",
		"total_amount": "19.90",
		"sign_type":    "RSA2",
	}
	// 用私钥按 RSA2 规则对原文签名
	digest := sha256.Sum256([]byte(alipaySignContent(params)))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	params["sign"] = base64.StdEncoding.EncodeToString(sig)

	if ok, reason := verifyAlipayCallback(params, provider); !ok {
		t.Fatalf("valid alipay RSA2 callback should verify, reason=%q", reason)
	}

	// 篡改金额后签名失效
	tampered := map[string]string{}
	for k, v := range params {
		tampered[k] = v
	}
	tampered["total_amount"] = "0.01"
	if ok, _ := verifyAlipayCallback(tampered, provider); ok {
		t.Fatal("tampered alipay amount must fail RSA2 verification")
	}

	// 错误公钥（另一把密钥）应拒绝
	otherKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	otherDer, _ := x509.MarshalPKIXPublicKey(&otherKey.PublicKey)
	wrong := PaymentProviderConfig{ID: "alipay", AppID: "2021000000", PublicKey: base64.StdEncoding.EncodeToString(otherDer)}
	if ok, _ := verifyAlipayCallback(params, wrong); ok {
		t.Fatal("verification with wrong public key must fail")
	}
}

// fail-closed：易支付未配置商户号(pid)时必须拒绝，即便签名正确（防 pid 校验被跳过形成绕过）。
func TestVerifyYipayRejectsUnconfiguredMerchant(t *testing.T) {
	provider := PaymentProviderConfig{ID: "yipay", APIKey: "k"} // 没有 MerchantID/AppID
	params := signedYipayParams("k", map[string]string{
		"pid": "anything", "out_trade_no": "O", "money": "1.00", "trade_status": "TRADE_SUCCESS",
	})
	if ok, _ := verifyYipayCallback(params, provider); ok {
		t.Fatal("must reject when merchant id (pid) is not configured (fail-closed)")
	}
}

// fail-closed：支付宝未配置 AppID 时必须拒绝。
func TestVerifyAlipayRejectsUnconfiguredAppID(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	der, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	provider := PaymentProviderConfig{ID: "alipay", PublicKey: base64.StdEncoding.EncodeToString(der)} // 无 AppID
	params := map[string]string{
		"app_id": "2021000000", "out_trade_no": "O", "trade_status": "TRADE_SUCCESS", "total_amount": "1.00", "sign_type": "RSA2",
	}
	digest := sha256.Sum256([]byte(alipaySignContent(params)))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	params["sign"] = base64.StdEncoding.EncodeToString(sig)
	if ok, _ := verifyAlipayCallback(params, provider); ok {
		t.Fatal("must reject when alipay AppID is not configured (fail-closed)")
	}
}

func TestRealPaymentAck(t *testing.T) {
	if realPaymentAck("yipay") != "success" {
		t.Fatal("yipay ack should be 'success'")
	}
	if realPaymentAck("alipay") != "success" {
		t.Fatal("alipay ack should be 'success'")
	}
	if realPaymentAck("wechat_pay") == "success" {
		t.Fatal("wechat_pay ack should be its JSON form, not plain success")
	}
}

func TestPaymentAmountsEqual(t *testing.T) {
	if !paymentAmountsEqual(9.90, 9.90) {
		t.Fatal("equal amounts should match")
	}
	if paymentAmountsEqual(9.90, 9.80) {
		t.Fatal("0.10 apart should not match")
	}
}
