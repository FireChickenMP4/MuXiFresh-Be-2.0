package response

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"

	"MuXiFresh-Be-2.0/common/xerr"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

const successCode = http.StatusOK

// genericErrorMsg 用于驱动/网络等内部错误，避免把实现细节回传给客户端；
// 细节只写入服务端日志。
const genericErrorMsg = "服务器开小差啦,稍后再来试一试"

// internalPatterns 覆盖驱动与网络错误的典型文案；命中即替换为通用文案。
// 业务错误（权限、验证码、参数校验等）保持原样，避免收口误伤前端提示。
var internalPatterns = []string{
	"mongo", "bson", "objectid", "invalid object id", "invalid hex",
	"connection refused", "no such host", "dial tcp", "i/o timeout",
	"context deadline", "context canceled", "deadline exceeded",
	"server selection", "duplicate key", "unexpected eof", "broken pipe",
	"transport is closing", "redis:", "redis nil",
}

type Body struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func Response(w http.ResponseWriter, resp interface{}, err error) {
	var body Body
	if err != nil {
		body.Code = -1
		var codeErr *xerr.CodeError
		if errors.As(err, &codeErr) {
			body.Msg = codeErr.GetErrMsg()
		} else {
			detail := errorDetail(err)
			if isInternalError(err, detail) {
				body.Msg = genericErrorMsg
				logx.Errorf("response internal error: %v", err)
			} else {
				body.Msg = detail
			}
		}
	} else {
		body.Code = successCode
		body.Msg = "OK"
		body.Data = resp
	}
	httpx.OkJson(w, body)
}

// errorDetail 去掉 gRPC 状态包装与 xerr 序列化前缀，还原业务文案。
func errorDetail(err error) string {
	msg := err.Error()
	if strings.HasPrefix(msg, "rpc error: code = ") {
		if idx := strings.Index(msg, " desc = "); idx >= 0 {
			msg = msg[idx+len(" desc = "):]
		}
	}
	if strings.HasPrefix(msg, "ErrCode:") {
		if idx := strings.Index(msg, "ErrMsg:"); idx >= 0 {
			msg = msg[idx+len("ErrMsg:"):]
		}
	}
	return msg
}

func isInternalError(err error, detail string) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	lower := strings.ToLower(detail)
	for _, p := range internalPatterns {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}
