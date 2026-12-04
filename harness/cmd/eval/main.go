package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"dari/harness/api"
	"dari/harness/config"
	"dari/harness/eval"
	"dari/harness/version"
)

const (
	serverURLEnv = "SERVER_URL"
	suitesDir    = "evals/suites"
	runsDir      = "evals/runs"
)

var testdataDir = filepath.Join(suitesDir, string(eval.Coding), "testdata")

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	parsed, err := parseArgs(os.Args[1:])
	if err != nil {
		return err
	}
	if err := config.RejectMoved(); err != nil {
		return err
	}
	harness, err := version.Read()
	if err != nil {
		return err
	}
	serverURL, err := config.RequireURL(serverURLEnv)
	if err != nil {
		return err
	}
	info, err := api.GetSettings(ctx, serverURL.String())
	if err != nil {
		return err
	}
	merged, err := preflight(info, parsed)
	if err != nil {
		return err
	}
	cases, err := eval.Load(suitesDir, parsed.suites)
	if err != nil {
		return err
	}
	env := environment(parsed, merged, serverURL.String())

	record := eval.Run{StartedAt: time.Now(), Harness: harness, Settings: merged.API(), Suites: parsed.suites, Broker: info.Broker}
	for _, c := range cases {
		result := eval.Evaluate(ctx, env, c)
		fmt.Println(eval.FormatResult(result))
		record.Results = append(record.Results, result)
	}
	record.Summary = eval.Summarize(record.Results)

	path, err := eval.Record(record, runsDir)
	if err != nil {
		return err
	}
	fmt.Println()
	fmt.Print(eval.FormatSummary(record.Summary))
	fmt.Println("saved", path)
	return nil
}

var errMarketNeedsFixture = errors.New("the market suite only runs against the fixture broker; start the server with -fixture (make run:eval:market does)")
