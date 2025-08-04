package common

// PluckConfig represents the main configuration structure for pluck operations
type PluckConfig struct {
	Flags      PluckCmdFlags
	Args       []string
	WorkingDir string
}

// PluckCmdFlags represents common command flags
type PluckCmdFlags struct {
	Directory *string
	Verbose   *bool
	DryRun    *bool
}
