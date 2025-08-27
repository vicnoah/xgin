package util

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vicnoah/elib/pkg/transport/grpc"
	"google.golang.org/grpc/metadata"
)

// MockGRPC  创建一个grpc上下文，并将请求头和请求信息添加到上下文中
func MockGRPC(ctx *gin.Context, fullmethodName string) (context.Context, error) {
	md := metadata.New(map[string]string{})

	headers := ctx.Request.Header

	// 遍历所有的header
	for key, values := range headers {
		md.Append(strings.ToLower(key), values...)
	}
	md.Append("url", ctx.Request.URL.String())

	return grpc.NewContext(metadata.NewIncomingContext(ctx.Request.Context(), md), fullmethodName), nil
}
