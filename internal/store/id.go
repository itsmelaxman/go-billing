package store

import "time"

func NewID() string {
	return time.Now().Format("20060102150405.000000000")
}
