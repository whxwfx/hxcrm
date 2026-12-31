package request

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

// Bind 严格解码 JSON 请求体。未知字段、空值和多个 JSON 值都会拒绝。
func Bind(c *gin.Context, v any) bool {
	err := decodeBody(c.Request.Body, v)
	if err == nil {
		return true
	}
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		response.Fail(c, ecode.E("bind", ecode.ErrCodePayloadTooLarge, "", err))
	} else {
		response.Fail(c, ecode.E("bind", ecode.ErrCodeInvalidRequest, "", err))
	}
	return false
}

func decodeBody(body io.Reader, v any) error {
	if body == nil {
		return io.EOF
	}
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	// 通过接口指针解码，用来区分 null 和空对象。
	if err := dec.Decode(&v); err != nil {
		return err
	}
	if v == nil {
		return errors.New("expected JSON object")
	}
	if err := dec.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		if err != nil {
			return err
		}
		return errors.New("multiple JSON values")
	}
	return binding.Validator.ValidateStruct(v)
}

// Meta 从请求中取出客户端地址、User-Agent 和请求号。
func Meta(c *gin.Context) spec.ClientMeta {
	return spec.ClientMeta{IP: c.ClientIP(), UserAgent: c.GetHeader("User-Agent"), RequestID: c.GetString("request_id")}
}

// ParseID 解析路径参数 id。格式无效时按资源不存在处理。
func ParseID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, ecode.E("parseID", ecode.ErrCodeNotFound, "", err))
		return uuid.Nil, false
	}
	return id, true
}
