package extention

import (
	"strconv"
	"time"
)

func ParseTTL(value string) (time.Duration, error) {
	minutes, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, err
	}

	return time.Duration(minutes) * time.Minute, nil
}
