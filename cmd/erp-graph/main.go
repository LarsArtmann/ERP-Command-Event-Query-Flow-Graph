package main

import (
	"context"
	"fmt"
	"os"

	cmdguard "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/cli"
)

var version = "dev"

func main() {
	app, err := buildCLI()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	app.ExecuteAndExit(context.Background())
}

func buildCLI() (*cmdguard.CLI[cli.Config], error) {
	app, err := cmdguard.NewCLI("erp-graph", "Compile the GFL model of the ERP into graphs and an EventCatalog",
		cli.Config{},
		cmdguard.WithCLILong("erp-graph compiles model/ (GFL) plus schemas/ and blueprint.yaml into a checked causal model, EventCatalog trees, D2 and SVG graphs."),
		cmdguard.WithCLIVersion(version),
	)
	if err != nil {
		return nil, err
	}

	builder := cmdguard.NewBuilder(app)

	lintCmd, err := cli.NewLint()
	cmdguard.Try(builder, lintCmd, err)

	rulesCmd, err := cli.NewRules()
	cmdguard.Try(builder, rulesCmd, err)

	if err := builder.Build(); err != nil {
		return nil, err
	}

	return app, nil
}
