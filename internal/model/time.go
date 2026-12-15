package model

import "time"

func NowUTC() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func NowUnix() int64 {
	return time.Now().Unix()
}