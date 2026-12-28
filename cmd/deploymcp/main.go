// Command deploymcp exposes one simulated environment, either as MCP tools
// for Claude or as commands for people and CI.
//
//	deploymcp -env dev serve
//	deploymcp -env dev release <version> [ticket]
//	deploymcp -env dev status|rollback|stop
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/firmannf/mini-url-shortener/internal/deploy"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "deploy:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	name := flag.String("env", "", "dev, staging or prod")
	flag.Parse()
	env, err := deploy.New(".", *name)
	if err != nil {
		return err
	}

	switch flag.Arg(0) {
	case "serve":
		return serve(ctx, env)
	case "release":
		if flag.NArg() < 2 {
			return errors.New("usage: deploymcp -env <name> release <version> [ticket]")
		}
		return show(env.Release(ctx, flag.Arg(1), flag.Arg(2)))
	case "status":
		return show(env.Status(ctx))
	case "rollback":
		return show(env.Rollback(ctx))
	case "stop":
		return env.Stop(ctx)
	default:
		return errors.New("usage: deploymcp -env <name> serve|release|status|rollback|stop")
	}
}

func show(result any, err error) error {
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}

type releaseInput struct {
	Version string `json:"version" jsonschema:"what to release: a commit SHA, or a version tag such as v1.0.0, which production requires"`
	Ticket  string `json:"ticket,omitempty" jsonschema:"approved change ticket, required in production"`
}

func serve(ctx context.Context, env *deploy.Environment) error {
	server := mcp.NewServer(&mcp.Implementation{Name: "deploy-" + env.Name, Version: "1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "release", Description: "Release a version to " + env.Name},
		func(ctx context.Context, _ *mcp.CallToolRequest, in releaseInput) (*mcp.CallToolResult, deploy.State, error) {
			state, err := env.Release(ctx, in.Version, in.Ticket)
			return nil, state, err
		})
	mcp.AddTool(server, &mcp.Tool{Name: "status", Description: "Send smoke test traffic to " + env.Name + " and report redirect error rate and response time"},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, deploy.Status, error) {
			status, err := env.Status(ctx)
			return nil, status, err
		})
	mcp.AddTool(server, &mcp.Tool{Name: "rollback", Description: "Make the previous version live again in " + env.Name},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, deploy.State, error) {
			state, err := env.Rollback(ctx)
			return nil, state, err
		})
	return server.Run(ctx, &mcp.StdioTransport{})
}
