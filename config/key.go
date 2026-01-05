package config

import "os"

var (
	ACCESS_LECTURER_KEY []byte
)

func (c *Config) InitKeys() {
	ACCESS_LECTURER_KEY = []byte(os.Getenv("ACCESS_KEY_LECTURER"))
}