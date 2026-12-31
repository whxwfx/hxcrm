package request

import (
	"testing"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func TestBindingValidatorEngine(t *testing.T) {
	if _, ok := binding.Validator.Engine().(*validator.Validate); !ok {
		t.Fatal("gin binding validator is not go-playground/validator")
	}
}
