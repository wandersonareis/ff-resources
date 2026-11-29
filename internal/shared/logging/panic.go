package loggingService

import (
	"errors"
	"runtime/debug"

	"github.com/rs/zerolog"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func HandleWailsPanic(details *application.PanicDetails) {
	if details == nil {
		return
	}
	fields := Fields{
		"stage": "wails",
		"stack": SanitizeStack(details.StackTrace),
	}
	if details.Error != nil {
		fields["error_code"] = ErrorCode(details.Error)
	}
	emitEvent(zerolog.ErrorLevel, "app.panic", "Panic capturado pelo Wails", fields)
}

func LogPanic(value any) {
	var err error
	if typed, ok := value.(error); ok {
		err = typed
	} else {
		err = errors.New("panic sem erro tipado")
	}
	fields := Fields{
		"stage":      "main",
		"stack":      SanitizeStack(string(debug.Stack())),
		"error_code": ErrorCode(err),
	}
	emitEvent(zerolog.ErrorLevel, "app.panic", "Panic capturado pela aplicação", fields)
}
