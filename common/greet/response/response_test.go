package response

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"MuXiFresh-Be-2.0/common/xerr"
)

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder) Body {
	t.Helper()
	var body Body
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return body
}

func TestResponseUsesFrontendSuccessCode(t *testing.T) {
	recorder := httptest.NewRecorder()

	Response(recorder, map[string]bool{"flag": true}, nil)

	if recorder.Code != http.StatusOK {
		t.Fatalf("unexpected HTTP status: %d", recorder.Code)
	}

	body := decodeBody(t, recorder)
	if body.Code != http.StatusOK {
		t.Fatalf("expected application success code %d, got %d", http.StatusOK, body.Code)
	}
	if body.Msg != "OK" {
		t.Fatalf("unexpected success message: %q", body.Msg)
	}
}

func TestResponseMasksInternalErrorDetails(t *testing.T) {
	cases := []error{
		errors.New("mongo: connection refused at 10.0.0.1"),
		errors.New("rpc error: code = Unknown desc = mongo: server selection timeout"),
		&net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")},
	}
	for _, err := range cases {
		recorder := httptest.NewRecorder()
		Response(recorder, nil, err)

		body := decodeBody(t, recorder)
		if body.Code != -1 {
			t.Fatalf("expected application error code -1, got %d", body.Code)
		}
		if body.Msg != genericErrorMsg {
			t.Fatalf("expected generic error message for %v, got %q", err, body.Msg)
		}
		if strings.Contains(body.Msg, "mongo") || strings.Contains(body.Msg, "10.0.0.1") {
			t.Fatalf("internal error details leaked: %q", body.Msg)
		}
	}
}

func TestResponsePreservesBusinessErrors(t *testing.T) {
	cases := []error{
		errors.New("verify code failed"),
		errors.New("permission denied"),
		errors.New("rpc error: code = Unknown desc = ErrCode:200002，ErrMsg:用户邮箱已经被注册"),
	}
	for _, err := range cases {
		recorder := httptest.NewRecorder()
		Response(recorder, nil, err)

		body := decodeBody(t, recorder)
		if body.Code != -1 {
			t.Fatalf("expected application error code -1, got %d", body.Code)
		}
		if body.Msg == genericErrorMsg {
			t.Fatalf("business error should not be masked: %v", err)
		}
	}
}

func TestResponseKeepsCodeErrorMessage(t *testing.T) {
	recorder := httptest.NewRecorder()

	Response(recorder, nil, xerr.NewErrCodeMsg(xerr.SERVER_COMMON_ERROR, "邮件发送繁忙，请稍后重试"))

	body := decodeBody(t, recorder)
	if body.Code != -1 {
		t.Fatalf("expected application error code -1, got %d", body.Code)
	}
	if body.Msg != "邮件发送繁忙，请稍后重试" {
		t.Fatalf("unexpected error message: %q", body.Msg)
	}
}
