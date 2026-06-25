package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"wilayahid/internal/config"
)

var (
	cfgFile     string
	datasetPath string
	logger      *zap.Logger
)

func main() {
	var err error
	logger, err = zap.NewProduction()
	if err != nil {
		fmt.Fprintf(os.Stderr, "init logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync() //nolint:errcheck

	rootCmd := &cobra.Command{
		Use:   "wilayah",
		Short: "WilayahID CLI for dataset validation, import, and release management",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if datasetPath == "" {
				cfg, err := config.Load(cfgFile)
				if err != nil {
					return err
				}
				datasetPath = cfg.DatasetPath()
			}
			return nil
		},
	}

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file path")
	rootCmd.PersistentFlags().StringVar(&datasetPath, "path", "", "dataset path (default from config)")

	rootCmd.AddCommand(newValidateCmd())
	rootCmd.AddCommand(newReleaseCmd())
	rootCmd.AddCommand(newImportCmd())
	rootCmd.AddCommand(newScaffoldCmd())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func loadConfig() (*config.Config, error) {
	return config.Load(cfgFile)
}
