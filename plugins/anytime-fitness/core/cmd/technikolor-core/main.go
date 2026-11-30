// technikolor-core: the Technikolor Media Anytime Fitness core MCP server.
//
// Holds the parts that must not live only in prompts: club profiles, the rules
// engine (budget caps, daily change limits, banned words, offer disclaimers),
// the approval queue, autopilot rules, and an append-only action log.
// Data lives in $TECHNIKOLOR_AF_DATA or ~/.technikolor-af/<club_id>/.
// Self-contained binary: no Python or Node needed on the owner's computer.
package main

import (
	"fmt"
	"os"

	"github.com/TechniKolor/Claude/plugins/anytime-fitness/core/af"
	"github.com/TechniKolor/Claude/plugins/anytime-fitness/core/mcp"
)

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println(af.ServerName, af.ServerVersion)
		return
	}
	s := &mcp.Server{Engine: af.NewEngine()}
	if err := s.ServeStdio(os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", af.ServerName, err)
		os.Exit(1)
	}
}
