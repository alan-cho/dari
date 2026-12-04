package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	herrors "dari/harness/errors"
	"dari/harness/market"
	"dari/harness/version"
)

const (
	modelWorkspaceName = "model workspace"
	brokerName         = "a broker"
)

var OutputsDir = filepath.Join(".dari", "outputs")

type Startup struct {
	Workspace string
	Broker    market.Broker
	OrderLog  string
	Harness   version.Harness
}

type Availability struct {
	Workspace bool
	Broker    bool
}

type Runtime struct {
	Enabled          []string
	MaxTurns         int64
	BashTimeoutS     int64
	OutputMax        int64
	MaxBarRows       int64
	MaxOrderNotional int64
	Model            string
	Strategy         string
}

type Config struct {
	Enabled  []string
	MaxTurns int
	Settings Settings
}

var requirements = map[string][]string{
	bashName:        {modelWorkspaceName},
	barsName:        {modelWorkspaceName, brokerName},
	quoteName:       {brokerName},
	accountName:     {brokerName},
	placeOrderName:  {brokerName},
	cancelOrderName: {brokerName},
}

func (s Startup) Availability() Availability {
	return Availability{Workspace: s.Workspace != "", Broker: s.Broker != nil}
}

func (a Availability) Missing(name string) string {
	var missing []string
	for _, need := range requirements[name] {
		if (need == modelWorkspaceName && !a.Workspace) || (need == brokerName && !a.Broker) {
			missing = append(missing, need)
		}
	}
	return strings.Join(missing, " and ")
}

func (a Availability) Available() []string {
	return slices.DeleteFunc(Names(), func(name string) bool { return a.Missing(name) != "" })
}

func NewConfig(startup Startup, runtime Runtime) Config {
	return Config{
		Enabled:  slices.Clone(runtime.Enabled),
		MaxTurns: int(runtime.MaxTurns),
		Settings: Settings{
			Workspace:   startup.Workspace,
			BashTimeout: time.Duration(runtime.BashTimeoutS) * time.Second,
			OutputMax:   int(runtime.OutputMax),
			Market: MarketSettings{
				Broker:           startup.Broker,
				MaxBarRows:       int(runtime.MaxBarRows),
				MaxOrderNotional: float64(runtime.MaxOrderNotional),
				OrderLog:         startup.OrderLog,
				Tags:             OrderTags{Model: runtime.Model, Strategy: runtime.Strategy, Harness: startup.Harness},
			},
		},
	}
}

func PrepareWorkspace(workspace string, serverDir string) (string, error) {
	absolute, err := filepath.Abs(workspace)
	if err != nil {
		return "", herrors.New(herrors.ToolSetup, err)
	}
	if containsPath(absolute, serverDir) {
		return "", herrors.New(herrors.ToolSetup, fmt.Errorf("model workspace %s contains the server directory %s", absolute, serverDir))
	}
	for _, dir := range []string{OutputsDir, DataDir} {
		if err := os.MkdirAll(filepath.Join(absolute, dir), 0o755); err != nil {
			return "", herrors.New(herrors.ToolSetup, err)
		}
	}
	return absolute, nil
}

func PrepareOrderLog(path string, workspace string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", herrors.New(herrors.ToolSetup, err)
	}
	if containsPath(workspace, absolute) {
		return "", herrors.New(herrors.ToolSetup, fmt.Errorf("order log %s is inside the model workspace %s, where bash could edit it", absolute, workspace))
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		return "", herrors.New(herrors.ToolSetup, err)
	}
	return absolute, nil
}

func containsPath(parent string, child string) bool {
	relative, err := filepath.Rel(parent, child)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
