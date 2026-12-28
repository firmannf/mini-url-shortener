// Command bandcheck compares the newest production reading with its normal
// range and writes an alert when a metric breaches.
//
//	bandcheck                 check the newest reading
//	bandcheck generate        rebuild the made-up 30-day history in ops/history
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"

	"go.yaml.in/yaml/v3"

	"github.com/firmannf/mini-url-shortener/internal/bands"
	"github.com/firmannf/mini-url-shortener/internal/deploy"
)

const historyDir = "ops/history"

type response struct {
	Action string   `yaml:"action" json:"action"`
	Tools  string   `yaml:"tools" json:"tools,omitempty"`
	Routes []string `yaml:"routes" json:"routes,omitempty"`
}

type config struct {
	Metrics map[string]struct {
		Unit     string  `yaml:"unit"`
		MinSigma float64 `yaml:"min_sigma"`
	} `yaml:"metrics"`
	Tiers map[bands.Tier]response `yaml:"tiers"`
}

type alert struct {
	Environment string          `json:"environment"`
	Metric      string          `json:"metric"`
	Unit        string          `json:"unit"`
	Result      bands.Result    `json:"result"`
	Response    response        `json:"response"`
	Reading     json.RawMessage `json:"newest_reading"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "bandcheck:", err)
		os.Exit(1)
	}
}

func run() error {
	name := flag.String("env", "prod", "dev, staging or prod")
	flag.Parse()
	if flag.Arg(0) == "generate" {
		return generate()
	}

	env, err := deploy.New(".", *name)
	if err != nil {
		return err
	}
	data, err := os.ReadFile("ops/bands.yaml")
	if err != nil {
		return err
	}
	var cfg config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("read ops/bands.yaml: %w", err)
	}
	lines, err := readLines(filepath.Join(env.Dir(), "readings.jsonl"))
	if err != nil {
		return err
	}

	names := make([]string, 0, len(cfg.Metrics))
	for metric := range cfg.Metrics {
		names = append(names, metric)
	}
	sort.Strings(names)

	var worst *alert
	for _, metric := range names {
		settings := cfg.Metrics[metric]
		result, err := check(metric, lines, settings.MinSigma)
		if err != nil {
			return fmt.Errorf("%s: %w", metric, err)
		}
		reply := cfg.Tiers[result.Tier]
		fmt.Printf("%-20s %8.2f %-3s normal %.2f +/- %.2f  tier %-6s %s\n",
			metric, result.Reading, settings.Unit, result.Mean, result.Sigma, result.Tier, result.Rule)
		if result.Breached() && (worst == nil || result.Tier > worst.Result.Tier) {
			worst = &alert{*name, metric, settings.Unit, result, reply, json.RawMessage(lines[len(lines)-1])}
		}
	}

	path := filepath.Join(env.Dir(), "alert.json")
	if worst == nil {
		fmt.Println("no alert: every metric is in its normal range")
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	out, err := json.MarshalIndent(worst, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(out, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("ALERT: %s reached %s. Response in ops/bands.yaml: %s. Details: var/envs/%s/alert.json\n",
		worst.Metric, worst.Result.Tier, worst.Response.Action, *name)
	return nil
}

func check(metric string, lines []string, minSigma float64) (bands.Result, error) {
	var history []float64
	data, err := os.ReadFile(filepath.Join(historyDir, metric+".json"))
	if err != nil {
		return bands.Result{}, err
	}
	if err := json.Unmarshal(data, &history); err != nil {
		return bands.Result{}, err
	}
	live := make([]float64, 0, len(lines))
	for _, line := range lines {
		var reading map[string]any
		if err := json.Unmarshal([]byte(line), &reading); err != nil {
			return bands.Result{}, err
		}
		value, ok := reading[metric].(float64)
		if !ok {
			return bands.Result{}, errors.New("missing from a reading")
		}
		live = append(live, value)
	}
	return bands.Replay(history, live, minSigma)
}

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("no readings yet: run `make traffic` first")
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

// generate writes 30 days of hourly readings from a fixed seed.
func generate() error {
	for metric, normal := range map[string]struct{ mean, sigma float64 }{
		"redirect_error_rate": {0.2, 0.05},
		"redirect_p95_ms":     {25, 3},
	} {
		// Each metric gets its own stream, so map order does not matter.
		stream := rand.New(rand.NewPCG(uint64(len(metric)), 1))
		readings := make([]float64, 30*24)
		for i := range readings {
			value := normal.mean + normal.sigma*stream.NormFloat64()
			readings[i] = math.Round(max(value, 0)*1000) / 1000
		}
		data, err := json.Marshal(readings)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(historyDir, metric+".json"), append(data, '\n'), 0o644); err != nil {
			return err
		}
	}
	return nil
}
