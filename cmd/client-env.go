package cmd

import "os"

func clientEnv(name string) string {
	return os.Getenv(name)
}
