package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func newScaffoldCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "scaffold",
		Short: "Scaffold dataset files",
	}

	villagesCmd := &cobra.Command{
		Use:   "villages",
		Short: "Create empty village files for province codes",
		RunE: func(cmd *cobra.Command, args []string) error {
			provinces, _ := cmd.Flags().GetString("provinces")
			basePath := datasetPath

			codes := strings.Split(provinces, ",")
			for _, code := range codes {
				code = strings.TrimSpace(code)
				if code == "" {
					continue
				}

				dir := filepath.Join(basePath, "villages")
				if err := os.MkdirAll(dir, 0o755); err != nil {
					return err
				}

				path := filepath.Join(dir, code+".json")
				if _, err := os.Stat(path); err == nil {
					continue
				}

				data, err := json.MarshalIndent([]any{}, "", "  ")
				if err != nil {
					return err
				}
				data = append(data, '\n')

				if err := os.WriteFile(path, data, 0o644); err != nil {
					return err
				}
				fmt.Printf("created %s\n", path)
			}

			return nil
		},
	}

	villagesCmd.Flags().String("provinces", "", "comma-separated province codes")
	_ = villagesCmd.MarkFlagRequired("provinces")

	cmd.AddCommand(villagesCmd)
	return cmd
}
