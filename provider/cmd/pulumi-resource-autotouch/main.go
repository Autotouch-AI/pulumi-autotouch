// Command pulumi-resource-autotouch runs the Pulumi resource provider for Autotouch AI.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	provider "github.com/Autotouch-AI/pulumi-autotouch/provider"
	"github.com/blang/semver"
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/integration"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version":
			fmt.Println(provider.Version)
			return
		case "--schema":
			srv := integration.NewServer(provider.Name, semver.MustParse(provider.Version), provider.Provider())
			resp, err := srv.GetSchema(p.GetSchemaRequest{Version: 0})
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %s\n", err.Error())
				os.Exit(1)
			}
			var raw any
			if err := json.Unmarshal([]byte(resp.Schema), &raw); err != nil {
				fmt.Fprintf(os.Stderr, "error: %s\n", err.Error())
				os.Exit(1)
			}
			pretty, err := json.MarshalIndent(raw, "", "  ")
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %s\n", err.Error())
				os.Exit(1)
			}
			fmt.Println(string(pretty))
			return
		}
	}
	if err := p.RunProvider(provider.Name, provider.Version, provider.Provider()); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err.Error())
		os.Exit(1)
	}
}
