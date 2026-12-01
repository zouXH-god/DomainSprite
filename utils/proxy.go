package utils

import "github.com/gin-gonic/gin"

// ConfigureTrustedProxies 仅允许本机反向代理提供客户端 IP；公网直连请求不能伪造来源头。
func ConfigureTrustedProxies(router *gin.Engine) error {
	return router.SetTrustedProxies([]string{"127.0.0.1", "::1"})
}
