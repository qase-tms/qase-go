package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config represents the main configuration structure
type Config struct {
	Mode          string            `json:"mode"`
	Fallback      string            `json:"fallback"`
	Debug         bool              `json:"debug"`
	Environment   string            `json:"environment"`
	CaptureLogs   bool              `json:"captureLogs"`
	StatusMapping map[string]string `json:"statusMapping,omitempty"`
	Logging       LoggingConfig     `json:"logging,omitempty"`
	Report        ReportConfig      `json:"report"`
	TestOps       TestOpsConfig     `json:"testops"`
}

// ReportConfig represents report configuration
type ReportConfig struct {
	Driver     string           `json:"driver"`
	Connection ConnectionConfig `json:"connection"`
}

// ConnectionConfig represents connection configuration for report
type ConnectionConfig struct {
	Local LocalConfig `json:"local"`
}

// LocalConfig represents local file system configuration
type LocalConfig struct {
	Path   string `json:"path"`
	Format string `json:"format"`
}

// TestOpsConfig represents TestOps configuration
type TestOpsConfig struct {
	API          APIConfig   `json:"api"`
	Run          RunConfig   `json:"run"`
	Defect       bool        `json:"defect"`
	Project      string      `json:"project"`
	Batch        BatchConfig `json:"batch"`
	StatusFilter []string    `json:"statusFilter,omitempty"`
}

// APIConfig represents API configuration
type APIConfig struct {
	Token string `json:"token"`
	Host  string `json:"host"`
}

// RunConfig represents test run configuration
type RunConfig struct {
	// ID of an existing run. Without it the reporter creates a run.
	ID          *int64 `json:"id,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	// Complete defaults to true for a run the reporter creates and to false
	// for a run given by ID, which may still receive results from elsewhere.
	Complete *bool `json:"complete,omitempty"`
}

// BatchConfig represents batch configuration
type BatchConfig struct {
	Size int `json:"size"`
}

// LoggingConfig represents logging configuration
type LoggingConfig struct {
	Console bool `json:"console"`
	File    bool `json:"file"`
}

// NewConfig creates a new configuration with default values
func NewConfig() *Config {
	return &Config{
		Mode:        "off",
		Fallback:    "off",
		Debug:       false,
		Environment: "local",
		CaptureLogs: false,
		Logging: LoggingConfig{
			Console: true,
			File:    true,
		},
		Report: ReportConfig{
			Driver: "local",
			Connection: ConnectionConfig{
				Local: LocalConfig{
					Path:   "./build/qase-report",
					Format: "json",
				},
			},
		},
		TestOps: TestOpsConfig{
			API: APIConfig{
				Token: "",
				Host:  "qase.io",
			},
			Run:     RunConfig{},
			Defect:  false,
			Project: "",
			Batch: BatchConfig{
				Size: DefaultBatchSize,
			},
		},
	}
}

// LoadFromEnvironment loads configuration from environment variables
// Using the same environment variable names as qase-java-commons
func (c *Config) LoadFromEnvironment() {
	// Main configuration
	if mode := os.Getenv(QaseModeEnvVar); mode != "" {
		c.Mode = mode
	}
	if fallback := os.Getenv(QaseFallbackEnvVar); fallback != "" {
		c.Fallback = fallback
	}
	if debug := os.Getenv(QaseDebugEnvVar); debug != "" {
		c.Debug = strings.ToLower(debug) == "true"
	}
	if env := os.Getenv(QaseEnvironmentEnvVar); env != "" {
		c.Environment = env
	}
	if captureLogs := os.Getenv(QaseCaptureLogsEnvVar); captureLogs != "" {
		c.CaptureLogs = strings.ToLower(captureLogs) == "true"
	}

	// Logging configuration
	if console := os.Getenv(QaseLoggingConsoleEnvVar); console != "" {
		c.Logging.Console = strings.ToLower(console) == "true"
	}
	if file := os.Getenv(QaseLoggingFileEnvVar); file != "" {
		c.Logging.File = strings.ToLower(file) == "true"
	}

	// Report configuration
	if driver := os.Getenv(QaseReportDriverEnvVar); driver != "" {
		c.Report.Driver = driver
	}
	if path := os.Getenv(QaseReportConnectionPathEnvVar); path != "" {
		c.Report.Connection.Local.Path = path
	}
	if format := os.Getenv(QaseReportConnectionFormatEnvVar); format != "" {
		c.Report.Connection.Local.Format = format
	}

	// TestOps API configuration
	if token := os.Getenv(QaseTestOpsAPITokenEnvVar); token != "" {
		c.TestOps.API.Token = token
	}
	if host := os.Getenv(QaseTestOpsAPIHostEnvVar); host != "" {
		c.TestOps.API.Host = host
	}

	// TestOps Run configuration
	if runID := os.Getenv(QaseTestOpsRunIDEnvVar); runID != "" {
		if id, err := strconv.ParseInt(runID, 10, 64); err == nil {
			c.TestOps.Run.ID = &id
		}
	}
	if title := os.Getenv(QaseTestOpsRunTitleEnvVar); title != "" {
		c.TestOps.Run.Title = title
	}
	if description := os.Getenv(QaseTestOpsRunDescriptionEnvVar); description != "" {
		c.TestOps.Run.Description = description
	}
	if complete := os.Getenv(QaseTestOpsRunCompleteEnvVar); complete != "" {
		value := strings.ToLower(complete) == "true"
		c.TestOps.Run.Complete = &value
	}

	// TestOps other configuration
	if defect := os.Getenv(QaseTestOpsDefectEnvVar); defect != "" {
		c.TestOps.Defect = strings.ToLower(defect) == "true"
	}
	if project := os.Getenv(QaseTestOpsProjectEnvVar); project != "" {
		c.TestOps.Project = project
	}
	if batchSize := os.Getenv(QaseTestOpsBatchSizeEnvVar); batchSize != "" {
		if size, err := strconv.Atoi(batchSize); err == nil {
			c.TestOps.Batch.Size = size
		}
	}
	if statusFilter := os.Getenv(QaseTestOpsStatusFilterEnvVar); statusFilter != "" {
		// Parse comma-separated status values
		statuses := strings.Split(statusFilter, ",")
		for i, status := range statuses {
			statuses[i] = strings.TrimSpace(status)
		}
		c.TestOps.StatusFilter = statuses
	}

	// Status mapping configuration
	if statusMapping := os.Getenv(QaseStatusMappingEnvVar); statusMapping != "" {
		// Parse comma-separated mapping pairs in format "from=to,from2=to2"
		mappings := make(map[string]string)
		pairs := strings.Split(statusMapping, ",")
		for _, pair := range pairs {
			pair = strings.TrimSpace(pair)
			if pair == "" {
				continue
			}

			parts := strings.SplitN(pair, "=", 2)
			if len(parts) == 2 {
				from := strings.TrimSpace(parts[0])
				to := strings.TrimSpace(parts[1])
				if from != "" && to != "" {
					mappings[from] = to
				}
			}
		}
		if len(mappings) > 0 {
			c.StatusMapping = mappings
		}
	}
}

// LoadFromFile loads configuration from JSON file
func LoadFromFile(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	config := NewConfig()
	if err := json.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return config, nil
}

// SaveToFile saves configuration to JSON file
func (c *Config) SaveToFile(filename string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	// Validate mode
	var validModes = VALID_MODES[:]
	if !contains(validModes, c.Mode) {
		return fmt.Errorf("invalid mode '%s', must be one of: %s", c.Mode, strings.Join(validModes, ", "))
	}

	// Validate fallback
	validFallbacks := VALID_FALLBACKS[:]
	if !contains(validFallbacks, c.Fallback) {
		return fmt.Errorf("invalid fallback '%s', must be one of: %s", c.Fallback, strings.Join(validFallbacks, ", "))
	}

	// Validate report format
	validFormats := []string{"json", "yaml"}
	if !contains(validFormats, c.Report.Connection.Local.Format) {
		return fmt.Errorf("invalid report format '%s', must be one of: %s", c.Report.Connection.Local.Format, strings.Join(validFormats, ", "))
	}

	// Validate TestOps configuration if mode is testops
	if c.Mode == MODE_TESTOPS {
		if c.TestOps.API.Token == "" {
			return fmt.Errorf("API token is required when mode is %s", MODE_TESTOPS)
		}
		if c.TestOps.Project == "" {
			return fmt.Errorf("project code is required when mode is %s", MODE_TESTOPS)
		}
		if c.TestOps.Run.ID != nil && *c.TestOps.Run.ID <= 0 {
			return fmt.Errorf("run ID must be positive, got %d", *c.TestOps.Run.ID)
		}

		// Validate status filter if provided
		if len(c.TestOps.StatusFilter) > 0 {
			validStatuses := VALID_STATUSES[:]
			for _, status := range c.TestOps.StatusFilter {
				if !contains(validStatuses, status) {
					return fmt.Errorf("invalid status '%s' in statusFilter, must be one of: %s", status, strings.Join(validStatuses, ", "))
				}
			}
		}
	}

	// Validate status mapping if provided
	if len(c.StatusMapping) > 0 {
		validStatuses := VALID_STATUSES[:]
		for from, to := range c.StatusMapping {
			from = strings.ToLower(strings.TrimSpace(from))
			to = strings.ToLower(strings.TrimSpace(to))

			// Check source status
			if !contains(validStatuses, from) {
				return fmt.Errorf("invalid source status '%s' in statusMapping, must be one of: %s", from, strings.Join(validStatuses, ", "))
			}

			// Check target status
			if !contains(validStatuses, to) {
				return fmt.Errorf("invalid target status '%s' in statusMapping, must be one of: %s", to, strings.Join(validStatuses, ", "))
			}

			// Prevent mapping to the same status
			if from == to {
				return fmt.Errorf("cannot map status '%s' to itself in statusMapping", from)
			}
		}
	}

	return nil
}

// GetBatchSize returns the number of results that may be sent in a single
// request. The configured value is clamped down to MaxBatchSize, because a
// larger request is rejected by the API with a non-retryable HTTP 413, and
// falls back to DefaultBatchSize when it is not a positive number.
func (c *Config) GetBatchSize() int {
	size := c.TestOps.Batch.Size

	if size <= 0 {
		return DefaultBatchSize
	}

	if size > MaxBatchSize {
		return MaxBatchSize
	}

	return size
}

// GetStatusMapping returns the status mapping configuration
func (c *Config) GetStatusMapping() map[string]string {
	if c.StatusMapping == nil {
		return make(map[string]string)
	}
	return c.StatusMapping
}

// helper function to check if slice contains a value
func contains(slice []string, value string) bool {
	for _, item := range slice {
		if item == value {
			return true
		}
	}
	return false
}
