package cli

import (
	"os"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/compile"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/gflsrc"
)

type Config struct {
	Root  string `flag:"root"  default:"."     help:"repository root that holds blueprint.yaml, model/ and schemas/"                              short:"r"`
	Build string `flag:"build" default:"build" help:"directory for derived files: the merged model, the catalog trees, the graphs and the site"`
	GFL   string `flag:"gfl"                  help:"path to the gfl binary (default: gfl on PATH, or GFL_BIN)"                                 env:"GFL_BIN"`
	Quiet bool   `flag:"quiet"                help:"print findings and results only"                                                               short:"q"`
}

func (c Config) runner() (gflsrc.Runner, error) {
	return gflsrc.FindRunner(c.GFL)
}

func (c Config) hints() map[string]string {
	hints := make(map[string]string, len(compile.Rules))

	for _, rule := range compile.Rules {
		hints[rule.ID] = rule.Hint
	}

	return hints
}

var stdout = os.Stdout
