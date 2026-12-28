package kafkautil

import (
	"fmt"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

const (
	_tool    = "pkg/kafkatools"
	_version = "v0.1.0"
)

// return the version string
func GetVersion() string {
	return fmt.Sprintf("%s v%s", _tool, _version)
}

// Override a property in the kafka.ConfigMap
func PropertyOverride(property, value string, config *kafka.ConfigMap) {
	if value != "" {
		config[property] = value
	}
}
