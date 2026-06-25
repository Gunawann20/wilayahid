package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/pressly/goose/v3"

	"wilayahid/internal/drivers/database"
	"wilayahid/internal/importer"
)

func newImportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import dataset into storage backends",
	}

	postgresCmd := &cobra.Command{
		Use:   "postgres",
		Short: "Import dataset into PostgreSQL",
		RunE: func(cmd *cobra.Command, args []string) error {
			dsn, _ := cmd.Flags().GetString("dsn")
			skipValidation, _ := cmd.Flags().GetBool("skip-validation")
			migrate, _ := cmd.Flags().GetBool("migrate")

			if dsn == "" {
				cfg, err := loadConfig()
				if err != nil {
					return err
				}
				dsn = cfg.Database.DSN
			}

			if migrate {
				db, err := goose.OpenDBWithDriver("postgres", dsn)
				if err != nil {
					return fmt.Errorf("open db for migration: %w", err)
				}
				defer db.Close()

				if err := goose.Up(db, "migrations"); err != nil {
					return fmt.Errorf("run migrations: %w", err)
				}
			}

			db, err := database.Connect(dsn)
			if err != nil {
				return err
			}

			imp := importer.NewPostgresImporter(db, logger)
			if err := imp.Import(cmd.Context(), datasetPath, skipValidation); err != nil {
				return err
			}

			fmt.Println("postgres import completed")
			return nil
		},
	}

	postgresCmd.Flags().String("dsn", "", "PostgreSQL DSN")
	postgresCmd.Flags().Bool("skip-validation", false, "skip dataset validation before import")
	postgresCmd.Flags().Bool("migrate", true, "run goose migrations before import")

	cmd.AddCommand(postgresCmd)
	return cmd
}
