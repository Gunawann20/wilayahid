package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"wilayahid/internal/release"
)

func newReleaseCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "release",
		Short: "Manage dataset releases",
	}

	buildCmd := &cobra.Command{
		Use:   "build",
		Short: "Build release changelog and migration files",
		RunE: func(cmd *cobra.Command, args []string) error {
			fromVersion, _ := cmd.Flags().GetString("from")
			toVersion, _ := cmd.Flags().GetString("to")
			fromPath, _ := cmd.Flags().GetString("from-path")
			toPath, _ := cmd.Flags().GetString("to-path")
			outputPath, _ := cmd.Flags().GetString("output-path")
			updateMetadata, _ := cmd.Flags().GetBool("update-metadata")

			if fromPath == "" {
				fromPath = fmt.Sprintf("data/snapshots/%s", fromVersion)
			}
			if toPath == "" {
				toPath = datasetPath
			}
			if outputPath == "" {
				outputPath = datasetPath
			}

			builder := release.NewBuilder(outputPath)
			if err := builder.Build(fromPath, toPath, fromVersion, toVersion, updateMetadata); err != nil {
				return err
			}

			fmt.Printf("release %s and migration %s_to_%s generated\n", toVersion, fromVersion, toVersion)
			return nil
		},
	}

	buildCmd.Flags().String("from", "", "source version label")
	buildCmd.Flags().String("to", "", "target version label")
	buildCmd.Flags().String("from-path", "", "source dataset directory")
	buildCmd.Flags().String("to-path", "", "target dataset directory")
	buildCmd.Flags().String("output-path", "", "output directory for release artifacts")
	buildCmd.Flags().Bool("update-metadata", false, "update metadata.json in target dataset")

	_ = buildCmd.MarkFlagRequired("from")
	_ = buildCmd.MarkFlagRequired("to")

	cmd.AddCommand(buildCmd)
	return cmd
}
