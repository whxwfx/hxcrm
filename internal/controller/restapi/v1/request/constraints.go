package request

import (
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func init() {
	if _, ok := binding.Validator.Engine().(*validator.Validate); !ok {
		panic("gin binding validator is not go-playground/validator")
	}
}
