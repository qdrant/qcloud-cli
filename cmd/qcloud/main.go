package main

import (
	"context"
	"fmt"
	"os"

	"github.com/qdrant/qcloud-cli/internal/cli"
	"github.com/qdrant/qcloud-cli/internal/state"
)

var (
	version           = "0.37.0" // x-releaser-pleaser-version
	versionPrerelease = "dev"
)

func versionString() string {
	if versionPrerelease != "" {
		return version + "-" + versionPrerelease
	}

	return version
}

func main() {
	ctx := context.Background()
	s := state.New(versionString())
	cmd := cli.NewRootCommand(s)
	cmd.SetContext(ctx)
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, cli.ErrorMessage(err))
		if hint := cli.ErrorHint(err, s.Config.ConsoleURL(), s.Config.AccountID()); hint != "" {
			fmt.Fprintln(os.Stderr, hint)
		}

		os.Exit(1)
	}
}
