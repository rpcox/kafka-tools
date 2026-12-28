package kafkautil

import (
	"fmt"
)

const (
	_tool    = "pkg/kafkatools"
	_version = "v0.1.0"
)

func GetVersion() string {
	return fmt.Sprintf("%s v%s", _tool, _version)
}
