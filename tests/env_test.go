package tests

import (
	"os"
	"testing"
)

func Test_env(t *testing.T) {
	value, ok := os.LookupEnv("Path")
	println("Key:", "Path")
	println("Value:", value)
	println("Exists:", ok)
}
