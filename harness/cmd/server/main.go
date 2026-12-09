package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"dari/harness/agent"
	"dari/harness/config"
	"dari/harness/market"
	"dari/harness/market/live"
	"dari/harness/server"
	"dari/harness/tools"
	"dari/harness/version"
)

const (
	serverURLEnv    = "SERVER_URL"
	alpacaKeyIDEnv  = "ALPACA_API_KEY_ID"
	alpacaSecretEnv = "ALPACA_API_SECRET_KEY"
	dariDir         = ".dari"
)

const (
	streamHeartbeat   = 5 * time.Second
	streamIdleTimeout = time.Minute
	listenerBuffer    = 256
)

type flags struct {
	modelWorkspace string
	orderLog       string
	liveFeed       market.Feed
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	parsed, err := parseFlags(os.Args[1:])
	if err != nil {
		return err
	}
	if err := config.RejectMoved(); err != nil {
		return err
	}
	serverURL, err := config.RequireURL(serverURLEnv)
	if err != nil {
		return err
	}
	startup, err := openStartup(parsed)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", serverURL.Host)
	if err != nil {
		return err
	}
	log.Printf("listening on %s, broker %s, live feed %s, model workspace %s, order log %s", listener.Addr(), market.Name(startup.Broker), parsed.liveFeed, startup.Workspace, startup.OrderLog)
	reads := server.Reads{Broker: startup.Broker, OrderLog: startup.OrderLog, MaxBarRows: int(agent.DefaultSettings(nil).MaxBarRows), Heartbeat: streamHeartbeat}
	if startup.Broker != nil {
		reads.Stream = live.NewHub(hubConfig(parsed.liveFeed))
	}
	return http.Serve(listener, server.NewHandler(agent.NewClient(startup), reads))
}

func hubConfig(feed market.Feed) live.Config {
	return live.Config{
		URL: feed.StreamURL(), KeyID: os.Getenv(alpacaKeyIDEnv), Secret: os.Getenv(alpacaSecretEnv), SymbolLimit: feed.SymbolLimit(),
		IdleTimeout: streamIdleTimeout, BackoffUnit: time.Second, Buffer: listenerBuffer,
	}
}

func parseFlags(args []string) (flags, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return flags{}, err
	}
	set := flag.NewFlagSet("server", flag.ContinueOnError)
	var parsed flags
	set.StringVar(&parsed.modelWorkspace, "model-workspace", filepath.Join(home, dariDir, "model-workspace"), "folder the model works in")
	set.StringVar(&parsed.orderLog, "order-log", filepath.Join(home, dariDir, "orders.jsonl"), "file every order is appended to")
	liveFeed := set.String("live-feed", string(market.IEXFeed), "Alpaca live data feed: iex, sip, or test")
	if err := set.Parse(args); err != nil {
		return flags{}, err
	}
	parsed.liveFeed, err = market.ParseFeed(*liveFeed)
	return parsed, err
}

func openStartup(parsed flags) (tools.Startup, error) {
	harness, err := version.Read()
	if err != nil {
		return tools.Startup{}, err
	}
	serverDir, err := os.Getwd()
	if err != nil {
		return tools.Startup{}, err
	}
	workspace, err := tools.PrepareWorkspace(parsed.modelWorkspace, serverDir)
	if err != nil {
		return tools.Startup{}, err
	}
	orderLog, err := tools.PrepareOrderLog(parsed.orderLog, workspace)
	if err != nil {
		return tools.Startup{}, err
	}
	broker, err := market.Open(os.Getenv(alpacaKeyIDEnv), os.Getenv(alpacaSecretEnv), parsed.liveFeed)
	if err != nil {
		return tools.Startup{}, err
	}
	return tools.Startup{Workspace: workspace, Broker: broker, OrderLog: orderLog, Harness: harness}, nil
}
