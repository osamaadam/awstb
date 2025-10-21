package main

import (
	"os"

	"github.com/osamaadam/awstb/cmd"
	"github.com/osamaadam/awstb/cmd/cognito"
)

func main() {
	cmd.AddCommand(cognito.NewCognitoCmd())

	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
