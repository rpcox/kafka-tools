package kafkautil

import (
	"bufio"
	"crypto/rand"
	"fmt"
	"os"
	"strings"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

const (
	_tool    = "pkg/kafkatools"
	_version = "v0.3.0"
)

// return the version string
func GetVersion() string {
	return fmt.Sprintf("%s %s", _tool, _version)
}

// Override a property in the kafka.ConfigMap
func PropertyOverride(property, value string, config kafka.ConfigMap) {
	if value != "" {
		config.SetKey(property, value)
	}
}

// Read a key=value file of Kafka properties
// Comments in the file are marked with '#' in column 0
func ReadConfig(configFile string) kafka.ConfigMap {

	m := make(map[string]kafka.ConfigValue)

	file, err := os.Open(configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config open: %s\n", err)
		os.Exit(ExitErrFileOpen)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "#") && len(line) != 0 {
			kv := strings.Split(line, "=")
			property := strings.TrimSpace(kv[0])
			value := strings.TrimSpace(kv[1])
			m[property] = value
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "config read: %s\n", err)
		os.Exit(ExitErrScanner)
	}

	return m
}

// Used for publishing fixed length random character strings
func RandString(length int) (string, error) {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	for i, b := range bytes {
		bytes[i] = chars[b%byte(len(chars))]
	}

	return string(bytes), nil
}

// SDG
