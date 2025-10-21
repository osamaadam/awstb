package main

import (
	"fmt"
	"os"

	"github.com/osamaadam/awstb/cmd"
	"github.com/osamaadam/awstb/cmd/cognito"
	"github.com/osamaadam/awstb/internal/ui"
)

func main() {
	cmd.AddCommand(cognito.NewCognitoCmd())

	if err := cmd.Execute(); err != nil {
		fmt.Fprint(os.Stderr, ui.FormatError(err))
		os.Exit(1)
	}
}
