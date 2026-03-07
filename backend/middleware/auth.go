package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"my-app/logger"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthConfig struct {
	APIKey         string
	APISecret      string
	RequestTimeout int
}

var authConfig *AuthConfig

func InitAuthConfig(apiKey, apiSecret string, timeout int) {
	authConfig = &AuthConfig{
		APIKey:         apiKey,
		APISecret:      apiSecret,
		RequestTimeout: timeout,
	}
}

func APIKeyAuth() gin.HandlerFunc {
	if authConfig == nil {
		panic("认证配置未初始化，请先调用 InitAuthConfig")
	}
	return func(c *gin.Context) {
		timestamp := c.GetHeader("X-Timestamp")
		signature := c.GetHeader("X-Signature")
		apiKey := c.GetHeader("X-API-Key")

		if timestamp == "" || signature == "" || apiKey == "" {
			logger.Warnf("认证失败: 缺少认证头 IP=%s", c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未授权访问"})
			c.Abort()
			return
		}

		ts, err := strconv.ParseInt(timestamp, 10, 64)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "无效的时间戳"})
			c.Abort()
			return
		}

		now := time.Now().Unix()
		if now-ts > int64(authConfig.RequestTimeout) || ts > now {
			logger.Warnf("认证失败: 请求已过期 IP=%s", c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "请求已过期"})
			c.Abort()
			return
		}

		if apiKey != authConfig.APIKey {
			logger.Warnf("认证失败: 无效的API Key IP=%s", c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "无效的API Key"})
			c.Abort()
			return
		}

		if !verifySignature(c, timestamp, signature) {
			logger.Warnf("认证失败: 签名验证失败 IP=%s", c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "签名验证失败"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func verifySignature(c *gin.Context, timestamp, signature string) bool {
	params := make(map[string]string)

	for key, values := range c.Request.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}

	params["timestamp"] = timestamp
	signStr := buildSignString(params)
	expectedSignature := calculateSignature(signStr)

	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

func buildSignString(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+params[key])
	}

	return strings.Join(parts, "&") + "&secret=" + authConfig.APISecret
}

func calculateSignature(data string) string {
	h := hmac.New(sha256.New, []byte(authConfig.APISecret))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}
