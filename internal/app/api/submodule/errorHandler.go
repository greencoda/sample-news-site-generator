package submodule

import (
	"fmt"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"go.uber.org/fx"

	gin_util "github.com/greencoda/pkg/util/gin"
)

var ErrorHandlerModule = fx.Module(
	"errorHandler",
	fx.Provide(
		func() (*gin_util.ErrorHandler, error) {
			v, ok := binding.Validator.Engine().(*validator.Validate)
			if !ok {
				return nil, fmt.Errorf("failed to get validator engine")
			}

			return gin_util.NewErrorHandler(v), nil
		},
	),
)
