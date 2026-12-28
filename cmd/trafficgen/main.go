// Command trafficgen sends visits to an environment and stores one reading.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/firmannf/mini-url-shortener/internal/deploy"
	"github.com/firmannf/mini-url-shortener/internal/traffic"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "trafficgen:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	name := flag.String("env", "prod", "dev, staging or prod")
	path := flag.String("profile", "ops/traffic/production.json", "traffic mix")
	flag.Parse()

	env, err := deploy.New(".", *name)
	if err != nil {
		return err
	}
	state, err := env.State()
	if err != nil {
		return err
	}
	if state.Current == "" {
		return errors.New("nothing is released to " + *name)
	}
	profile, err := traffic.LoadProfile(*path)
	if err != nil {
		return err
	}
	seen, err := traffic.Run(ctx, env.URL(), profile, uint64(time.Now().UnixNano()))
	if err != nil {
		return err
	}

	reading := map[string]any{
		"at":                  time.Now().UTC().Format(time.RFC3339),
		"version":             state.Current[:7],
		"requests":            seen.Requests,
		"redirect_error_rate": seen.ErrorRate(),
		"redirect_p95_ms":     seen.P95(),
	}
	line, err := json.Marshal(reading)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(env.Dir(), "readings.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(append(line, '\n')); err != nil {
		return errors.Join(err, file.Close())
	}
	fmt.Printf("%d visits to %s %s: redirect error rate %.2f%%, p95 %.2f ms\n",
		seen.Requests, *name, state.Current[:7], seen.ErrorRate(), seen.P95())
	return file.Close()
}
