package cmd

import (
	"os"

	"github.com/garrettkrohn/pluck/execwrap"
	"github.com/garrettkrohn/pluck/logger"
	"github.com/garrettkrohn/pluck/shell"
	"github.com/spf13/cobra"
)

type Dependencies struct {
	Shell shell.Shell
}

var (
	deps     Dependencies
	logLevel string // Variable to store the log level
)

func NewRootCmd(shell shell.Shell, version string) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:     "pluck",
		Short:   "A CLI tool for plucking files and directories",
		Long:    `Pluck is a CLI application for efficiently managing and extracting files and directories.`,
		Version: version,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			deps = Dependencies{
				Shell: shell,
			}

			// Initialize logger with the specified log level
			logger.LoggerInit(logLevel)
		},
	}

	// Add the log level flag
	rootCmd.PersistentFlags().StringVarP(&logLevel, "log", "l", "", "Set the log level (e.g., debug, info, warn, error)")

	return rootCmd
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute(version string) {
	execWrap := execwrap.NewExec()
	shell := shell.NewShell(execWrap)

	rootCmd := NewRootCmd(shell, version)

	// Add subcommands here when they are created
	// rootCmd.AddCommand(addCmd)
	// rootCmd.AddCommand(listCmd)

	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.pluck.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	// rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
