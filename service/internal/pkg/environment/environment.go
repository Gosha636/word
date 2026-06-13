package environment

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"word/internal/pkg/helpers"
	"word/internal/pkg/interfaces"
)

// Если переменная среды ENV=dev (без учета регистра значения), то задается переменная среды DEVELOPMENT=true.
func PrepareEnvVariables(l interfaces.Logger) {
	var logs bytes.Buffer

	env, ok := os.LookupEnv("ENV")
	if !ok {
		logMsg := "Переменная среды ENV не задана. Использую среду по-умолчанию prod\n"
		logs.WriteString(logMsg)

		env = "prod"
	}

	logMsg := fmt.Sprintf("Значение переменной среды ENV: [%s]\n", env)
	logs.WriteString(logMsg)

	if strings.EqualFold(env, "dev") {
		logMsg = "Устанавливаю переменную среды DEVELOPMENT в значение true. Для совместимости с либой config-reader финансов.\n"
		logs.WriteString(logMsg)

		err := os.Setenv("DEVELOPMENT", "true")
		if err != nil {
			logMsg = fmt.Sprintf("Не удалось устанавливить переменную среды DEVELOPMENT в значение true. Причина: [%v]\n", err)
			logs.WriteString(logMsg)
		}
	}

	l.WriteInfo(logs.String(), helpers.GetFunctionName())
}
