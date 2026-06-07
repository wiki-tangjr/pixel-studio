package app

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

func TestWechatV3SignatureAndDecrypt(t *testing.T) {
	// 平台密钥对（真实环境用微信平台证书的公钥验签）。
	platformKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	apiV3Key := "0123456789abcdef0123456789abcdef" // 32 字节

	// 1) 构造交易明文并 AES-256-GCM 加密成回调资源。
	plaintext := []byte(`{"out_trade_no":"ORD-7","transaction_id":"WX-1","trade_state":"SUCCESS","amount":{"total":1990,"currency":"CNY"}}`)
	nonce := "abcdefghijkl" // 12 字节
	aad := "transaction"
	block, _ := aes.NewCipher([]byte(apiV3Key))
	gcm, _ := cipher.NewGCM(block)
	ciphertext := gcm.Seal(nil, []byte(nonce), plaintext, []byte(aad))
	ctB64 := base64.StdEncoding.EncodeToString(ciphertext)

	// 2) 验证解密还原。
	decrypted, err := decryptWechatV3Resource(apiV3Key, ctB64, nonce, aad)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if string(decrypted) != string(plaintext) {
		t.Fatalf("decrypted mismatch: %s", decrypted)
	}

	// 3) 构造回调体并按 timestamp\nnonce\nbody\n 用平台私钥签名，验签应通过。
	body := `{"id":"evt1","event_type":"TRANSACTION.SUCCESS","resource":{"algorithm":"AEAD_AES_256_GCM","ciphertext":"` + ctB64 + `"}}`
	timestamp := "1700000000"
	hdrNonce := "RANDOMNONCE123"
	message := timestamp + "\n" + hdrNonce + "\n" + body + "\n"
	digest := sha256.Sum256([]byte(message))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, platformKey, crypto.SHA256, digest[:])
	sigB64 := base64.StdEncoding.EncodeToString(sig)

	if err := verifyWechatV3Signature(&platformKey.PublicKey, timestamp, hdrNonce, body, sigB64); err != nil {
		t.Fatalf("valid wechat signature should verify: %v", err)
	}

	// 4) 篡改 body 后验签必须失败。
	if err := verifyWechatV3Signature(&platformKey.PublicKey, timestamp, hdrNonce, body+" ", sigB64); err == nil {
		t.Fatal("tampered body must fail signature verification")
	}

	// 5) 错误 APIv3 密钥解密必须失败。
	if _, err := decryptWechatV3Resource("ffffffffffffffffffffffffffffffff", ctB64, nonce, aad); err == nil {
		t.Fatal("wrong APIv3 key must fail decryption")
	}

	// 6) 非 32 字节密钥被拒。
	if _, err := decryptWechatV3Resource("short", ctB64, nonce, aad); err == nil {
		t.Fatal("non-32-byte APIv3 key must be rejected")
	}
}
