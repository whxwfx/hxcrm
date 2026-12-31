package ecode

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// Adopt 把还没进入 ecode 的错误收成业务错误。已经是 AppError 的原样返回。
// 未知错误按内部错误包装，原始错误留在链上，只进日志。
func Adopt(op string, err error) error {
	if err == nil {
		return nil
	}
	var ae *AppError
	if errors.As(err, &ae) {
		if ae.Kind == Internal {
			if code := constraintCode(err); code != ErrCodeInternalError {
				return WrapCode(op, code, "", err)
			}
		}
		return err
	}
	if op == "" {
		op = "error"
	}
	return WrapCode(op, classify(err), "", err)
}

func classify(err error) Code {
	return constraintCode(err)
}

// Translate client-visible constraints without exposing SQL or values.
func constraintCode(err error) Code {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return ErrCodeAlreadyExists
		case "23503", "23P01":
			return ErrCodeConflict
		case "23514", "23502", "22001", "22P02":
			return ErrCodeInvalidRequest
		}
	}
	return ErrCodeInternalError
}
