package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"wilayahid/internal/dataset"
	"wilayahid/internal/validator"
)

func newValidateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate dataset integrity",
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := dataset.Load(datasetPath)
			if err != nil {
				return err
			}

			result := validator.Validate(data)
			if !result.OK() {
				fmt.Fprintln(os.Stderr, result.Error())
				os.Exit(1)
			}

			fmt.Println("dataset validation passed")
			return nil
		},
	}

	return cmd
}
