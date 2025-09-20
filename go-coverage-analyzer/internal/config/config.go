package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config holds the application configuration
type Config struct {
	// Analysis settings
	ExcludeDirs    []string  `mapstructure:"exclude_dirs"`
	IncludeTests   bool      `mapstructure:"include_tests"`
	CoverageThreshold float64 `mapstructure:"coverage_threshold"`
	
	// Output settings
	OutputFormat   string    `mapstructure:"output_format"`
	OutputDir      string    `mapstructure:"output_dir"`
	Verbose        bool      `mapstructure:"verbose"`
	
	// Template settings
	TemplateStyle  string    `mapstructure:"template_style"`
	OverwriteTests bool      `mapstructure:"overwrite_tests"`
	
	// Performance settings
	MaxConcurrency int       `mapstructure:"max_concurrency"`
}

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
	v := viper.New()
	
	// Set defaults
	setDefaults(v)
	
	// Set up configuration file locations
	v.SetConfigName("gocov")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("$HOME/.config/gocov")
	v.AddConfigPath("/etc/gocov")
	
	// Enable environment variable support
	v.SetEnvPrefix("GOCOV")
	v.AutomaticEnv()
	
	// Try to read config file (don't error if not found)
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}
	
	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, err
	}
	
	return &config, nil
}

// LoadFromFile loads configuration from a specific file
func LoadFromFile(configPath string) (*Config, error) {
	v := viper.New()
	setDefaults(v)
	
	// Set config file path
	v.SetConfigFile(configPath)
	
	// Enable environment variable support
	v.SetEnvPrefix("GOCOV")
	v.AutomaticEnv()
	
	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}
	
	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, err
	}
	
	return &config, nil
}

// Save saves the configuration to a file
func (c *Config) Save(configPath string) error {
	v := viper.New()
	
	// Set values from config struct
	v.Set("exclude_dirs", c.ExcludeDirs)
	v.Set("include_tests", c.IncludeTests)
	v.Set("coverage_threshold", c.CoverageThreshold)
	v.Set("output_format", c.OutputFormat)
	v.Set("output_dir", c.OutputDir)
	v.Set("verbose", c.Verbose)
	v.Set("template_style", c.TemplateStyle)
	v.Set("overwrite_tests", c.OverwriteTests)
	v.Set("max_concurrency", c.MaxConcurrency)
	
	// Create directory if it doesn't exist
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	return v.WriteConfigAs(configPath)
}

// setDefaults sets the default configuration values
func setDefaults(v *viper.Viper) {
	v.SetDefault("exclude_dirs", []string{"vendor", "testdata", ".git", "node_modules"})
	v.SetDefault("include_tests", false)
	v.SetDefault("coverage_threshold", 80.0)
	v.SetDefault("output_format", "console")
	v.SetDefault("output_dir", ".")
	v.SetDefault("verbose", false)
	v.SetDefault("template_style", "standard")
	v.SetDefault("overwrite_tests", false)
	v.SetDefault("max_concurrency", 4)
}