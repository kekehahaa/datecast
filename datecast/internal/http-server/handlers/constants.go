
package constantans

import (
	"os"
	"time"
)

func ParseStringToTime(envString string) time.Duration {
	ttlStr := os.Getenv(envString)

	duration, err := time.ParseDuration(ttlStr)
	if err != nil {
		duration = 5 * time.Minute
	}

	return duration
}

var AccessExpTime = ParseStringToTime("ACCESS_TOKEN_TTL")
var RefreshExpTime = ParseStringToTime("REFRESH_TOKEN_TTL")
