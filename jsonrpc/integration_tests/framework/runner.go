package framework

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"

	"go.yaml.in/yaml/v4"

	"github.com/CaliLuke/loom/jsonrpc/integration_tests/harness"
)

// RunnerConfig holds runner configuration
type RunnerConfig struct {
	// Parallel runs tests in parallel
	Parallel bool
	// Filter is a regex to filter scenarios by name
	Filter string
	// ServerURL overrides the server URL
	ServerURL string
	// SkipCodeGen requires an external server when enabled.
	SkipCodeGen bool
	// KeepGenerated keeps generated code after tests
	KeepGenerated bool
	// DefaultTimeout is the default timeout for operations
	DefaultTimeout time.Duration
	// Debug enables debug output
	Debug bool
}

// Runner executes JSON-RPC test scenarios
type Runner struct {
	config          Config
	runnerConfig    RunnerConfig
	testDir         string
	server          *harness.Server
	filterPattern   *regexp.Regexp
	executorFactory func(string) *executor
	// cli is the generated CLI, built once for all scenarios; nil when the
	// generated module has none.
	cli *harness.CLIClient
}

// NewRunner creates a new test runner
func NewRunner(scenariosPath string, opts ...RunnerOption) (*Runner, error) {
	data, err := os.ReadFile(scenariosPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read scenarios: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse scenarios: %w", err)
	}

	runnerConfig := loadRunnerConfig(config.Settings)
	ApplyOptions(&runnerConfig, opts...)
	if runnerConfig.SkipCodeGen && runnerConfig.ServerURL == "" {
		return nil, errors.New("skipping code generation requires an external server URL")
	}
	if runnerConfig.DefaultTimeout <= 0 {
		return nil, errors.New("scenario timeout must be positive")
	}
	pattern, err := ValidateFilter(runnerConfig.Filter)
	if err != nil {
		return nil, fmt.Errorf("invalid filter pattern: %w", err)
	}
	return &Runner{config: config, runnerConfig: runnerConfig, filterPattern: pattern}, nil
}

// SetExecutorFactory sets a custom executor factory
func (r *Runner) SetExecutorFactory(factory func(string) *executor) {
	r.executorFactory = factory
}

// TestDir returns the test directory path
func (r *Runner) TestDir() string {
	return r.testDir
}

// Run executes all test scenarios
func (r *Runner) Run(t *testing.T) {
	scenarios := r.filterScenarios()
	if len(scenarios) == 0 {
		t.Skip("No scenarios match filter")
	}

	serverURL := r.runnerConfig.ServerURL
	if serverURL == "" {
		serverURL = r.startLocalServer(t)
	}
	t.Logf("Running %d scenarios", len(scenarios))

	for _, scenario := range scenarios {
		t.Run(scenario.Name, func(t *testing.T) {
			if r.runnerConfig.Parallel {
				t.Parallel()
			}
			if scenario.Transport == TransportCLI && r.runnerConfig.ServerURL != "" {
				t.Skip("External servers have no locally generated CLI")
			}
			t.Logf("Starting scenario transport=%s method=%s", scenario.Transport, scenario.Request.GetMethod(scenario.Method))
			r.runScenario(t, serverURL, scenario)
		})
	}
}

// filterScenarios returns scenarios that match the filter
func (r *Runner) filterScenarios() []Scenario {
	if r.filterPattern == nil {
		return r.config.Scenarios
	}

	var filtered []Scenario
	for _, scenario := range r.config.Scenarios {
		if r.filterPattern.MatchString(scenario.Name) {
			filtered = append(filtered, scenario)
		}
	}
	return filtered
}

// collectMethods gets all unique methods from scenarios
func (r *Runner) collectMethods() map[string]MethodInfo {
	methods := make(map[string]MethodInfo)

	add := func(req Request, fallback string) {
		// Parse before stripping grpc_ for the wire. Both transports may share the same method.
		info, err := ParseMethod(cmp.Or(req.Method, fallback))
		if err != nil {
			return // Invalid methods exercise error responses.
		}
		name := info.Name()
		info.GRPC = info.GRPC || methods[name].GRPC
		methods[name] = info
	}
	for _, scenario := range r.config.Scenarios {
		if len(scenario.Batch) == 0 {
			add(scenario.Request, scenario.Method)
		}
		for _, req := range scenario.Batch {
			add(req, scenario.Method)
		}
	}

	return methods
}

func (r *Runner) startLocalServer(t *testing.T) string {
	t.Helper()
	if r.runnerConfig.KeepGenerated {
		tempDir, err := os.MkdirTemp("", "jsonrpc-test-*")
		if err != nil {
			t.Fatalf("Failed to create temp dir: %v", err)
		}
		r.testDir = tempDir
		t.Logf("KEEP_GENERATED: Test directory is %s", r.testDir)
	} else {
		r.testDir = t.TempDir()
	}

	methods := r.collectMethods()
	t.Logf("Generating code for %d methods", len(methods))
	if err := NewGenerator(r.testDir, methods).Generate(); err != nil {
		t.Fatalf("Failed to generate code: %v", err)
	}

	server, err := harness.StartServer(context.Background(), r.testDir, 0)
	if err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}
	r.server = server
	// Parallel scenarios run after Run returns, so keep the server alive until cleanup.
	t.Cleanup(r.stopServer)
	t.Logf("Server running at: %s", server.URL())
	if err := r.buildCLI(t, server.URL()); err != nil {
		t.Fatalf("Failed to build CLI: %v", err)
	}
	return server.URL()
}

// buildCLI builds the generated CLI once for all scenarios and removes it in
// a cleanup, which runs after the parallel scenarios. A module without a CLI
// leaves r.cli nil.
func (r *Runner) buildCLI(t *testing.T, serverURL string) error {
	t.Helper()

	cli, err := harness.NewCLIClient(r.testDir, serverURL)
	if errors.Is(err, harness.ErrCLINotFound) {
		t.Logf("No generated CLI: %v", err)
		return nil
	}
	if err != nil {
		return err
	}
	r.cli = cli
	t.Cleanup(func() {
		if err := cli.Close(); err != nil {
			t.Errorf("Failed to remove CLI: %v", err)
		}
	})
	return nil
}

func (r *Runner) stopServer() {
	if r.server == nil {
		return
	}
	if err := r.server.Stop(); err != nil {
		fmt.Printf("Failed to stop server: %v\n", err)
	}
	r.server = nil
}

func (r *Runner) runScenario(t *testing.T, serverURL string, scenario Scenario) {
	t.Helper()
	exec := &executor{serverURL: serverURL, cli: r.cli, debug: r.runnerConfig.Debug || os.Getenv("DEBUG") == "true"}
	if r.executorFactory != nil {
		exec = r.executorFactory(serverURL)
	}
	exec.timeout = r.runnerConfig.DefaultTimeout
	exec.Execute(t, scenario)
}

// Cleanup performs any necessary cleanup
func (r *Runner) Cleanup() {
	r.stopServer()

	if !r.runnerConfig.KeepGenerated && r.testDir != "" {
		os.RemoveAll(r.testDir) //nolint:errcheck
	}
}
