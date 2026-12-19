package auth

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Claims 是校验通过后提取的 JWT 声明。
type Claims struct {
	Sub      string
	Issuer   string
	Audience []string
	Scopes   []string
}

// Verifier 在进程内校验身份云签发的 RS256 JWT。
type Verifier struct {
	key      *rsa.PublicKey
	issuer   string
	audience string
	now      func() time.Time
}

// NewVerifier 读取静态 PEM 公钥文件；issuer / audience 为空时不做对应校验。
func NewVerifier(publicKeyPath, issuer, audience string) (*Verifier, error) {
	raw, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("auth: read public key: %w", err)
	}
	return NewVerifierFromPEM(string(raw), issuer, audience)
}

// NewVerifierFromPEM 用 PEM 内容构造校验器（无文件系统的容器部署用）。
func NewVerifierFromPEM(publicKeyPEM, issuer, audience string) (*Verifier, error) {
	block, _ := pem.Decode([]byte(publicKeyPEM))
	if block == nil {
		return nil, errors.New("auth: public key is not PEM")
	}
	var key *rsa.PublicKey
	if parsed, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		if rsaKey, ok := parsed.(*rsa.PublicKey); ok {
			key = rsaKey
		}
	}
	if key == nil {
		if rsaKey, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
			key = rsaKey
		}
	}
	if key == nil {
		return nil, errors.New("auth: public key is not RSA")
	}
	return &Verifier{key: key, issuer: issuer, audience: audience, now: time.Now}, nil
}

// Verify 校验签名、时效与可选 iss / aud。
func (v *Verifier) Verify(raw string) (*Claims, error) {
	claims, err := v.VerifyRaw(raw)
	if err != nil {
		return nil, err
	}
	if v.issuer != "" && claims.Issuer != v.issuer {
		return nil, ErrUnauthorized
	}
	if v.audience != "" && !hasString(claims.Audience, v.audience) {
		return nil, ErrUnauthorized
	}
	return claims, nil
}

// VerifyRaw 只校验签名与时效，返回 iss / aud / scope 供调用方按主体分支。
func (v *Verifier) VerifyRaw(raw string) (*Claims, error) {
	token := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "Bearer "))
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrUnauthorized
	}

	var header struct {
		Alg string `json:"alg"`
	}
	if err := decodeJSON(parts[0], &header); err != nil || header.Alg != "RS256" {
		return nil, ErrUnauthorized
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrUnauthorized
	}
	unsigned := parts[0] + "." + parts[1]
	digest := sha256.Sum256([]byte(unsigned))
	if err := rsa.VerifyPKCS1v15(v.key, crypto.SHA256, digest[:], sig); err != nil {
		return nil, ErrUnauthorized
	}

	var payload struct {
		Sub   string          `json:"sub"`
		Iss   string          `json:"iss"`
		Aud   json.RawMessage `json:"aud"`
		Scope json.RawMessage `json:"scope"`
		Exp   *int64          `json:"exp"`
		Nbf   *int64          `json:"nbf"`
	}
	if err := decodeJSON(parts[1], &payload); err != nil {
		return nil, ErrUnauthorized
	}
	if payload.Sub == "" {
		return nil, ErrUnauthorized
	}
	now := v.now()
	if payload.Exp == nil || now.Unix() >= *payload.Exp {
		return nil, ErrUnauthorized
	}
	if payload.Nbf != nil && now.Unix() < *payload.Nbf {
		return nil, ErrUnauthorized
	}
	return &Claims{
		Sub:      payload.Sub,
		Issuer:   payload.Iss,
		Audience: audienceList(payload.Aud),
		Scopes:   scopeList(payload.Scope),
	}, nil
}

func decodeJSON(part string, dst any) error {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}

func audienceList(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		if single == "" {
			return nil
		}
		return []string{single}
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err == nil {
		return list
	}
	return nil
}

func scopeList(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		if single == "" {
			return nil
		}
		return strings.Fields(single)
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err == nil {
		out := make([]string, 0, len(list))
		for _, item := range list {
			out = append(out, strings.Fields(item)...)
		}
		return out
	}
	return nil
}

func audienceContains(raw json.RawMessage, want string) bool {
	if len(raw) == 0 {
		return false
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		return single == want
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err == nil {
		for _, item := range list {
			if item == want {
				return true
			}
		}
	}
	return false
}
