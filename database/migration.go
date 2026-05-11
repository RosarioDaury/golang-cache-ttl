package database

import (
	"database/sql"
	"fmt"
	"inmemorycache/utils"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"plugin"

	"github.com/spf13/cobra"
)

var migrationDir = "database/migrations"
var (
	name string
)

type MigrationApplied struct {
	Name      string
	AppliedAt []uint8
}

func migrationTemplate(name string) string {
	return fmt.Sprintf(`
package main

import (
	"database/sql"
	"log"
)

const name = "%s"

func Up(sqlConnection *sql.DB) {
	// up migration
}

func Down(sqlConnection *sql.DB) {
	// down migration
}
`, name)
}

func createMigration(name string) {
	// CREATE FOLDER IF NOT EXISTS
	if _, err := os.Stat(migrationDir); os.IsNotExist(err) {
		err = os.MkdirAll(migrationDir, 0755)
		if err != nil {
			log.Fatal(err)
		}
	}

	fileName := strings.ToLower(name) + "_" + time.Now().Format("20060102150405")
	utils.CreateFile(fmt.Sprintf("%s/%s.go", migrationDir, fileName))
	utils.WriteFile(fmt.Sprintf("%s/%s.go", migrationDir, fileName), []byte(migrationTemplate(fileName)))

	log.Println("Migration file created: ", fmt.Sprintf("%s/%s.go", migrationDir, fileName))
}

func buildAllMigrations() {
	log.Println("Building all migrations")
	files, err := filepath.Glob(fmt.Sprintf("%s/*.go", migrationDir))
	if err != nil {
		log.Println("Error building all migrations", err)
		log.Fatal(err)
	}

	for _, file := range files {
		_, err := utils.ReadFile(file)
		if err != nil {
			log.Println("Error reading migration file", err)
			log.Fatal(err)
		}

		baseName := filepath.Base(file)
		baseName = baseName[:len(baseName)-3]
		outputFile := filepath.Join(migrationDir, baseName+".so")

		log.Println("Building migration: ", baseName)

		cmd := exec.Command("go", "build", "-buildmode=plugin", "-o", outputFile, file)

		output, err := cmd.CombinedOutput()
		if err != nil {
			log.Println("Error building migration", err)
			log.Println("Build output:", string(output)) // Print the actual error message
			log.Fatal("Build failed")
		}
		log.Println(string(output))
		log.Println("Migration built: ", outputFile)
	}
}

func applyMigration() {
	log.Println("Applying migrations")
	sqlConnection := GetDB()
	files, err := filepath.Glob(fmt.Sprintf("%s/*.so", migrationDir))
	if err != nil {
		log.Fatal(err)
	}

	sort.Strings(files)

	for _, file := range files {
		baseName := filepath.Base(file)
		plugin, err := plugin.Open(file)
		if err != nil {
			log.Fatal(err)
		}

		if FetchMigrationByName(baseName) {
			log.Println("Migration already applied: ", baseName)
			continue
		}

		upFunc, err := plugin.Lookup("Up")
		if err != nil {
			log.Fatal(err)
		}

		upFunc.(func(sqlConnection *sql.DB))(sqlConnection)
		log.Println("Migration applied: ", file)
		RegisterMigrationApplied(baseName)
	}
	log.Println("All migrations applied")
}

func FetchMigrationsApplied() []MigrationApplied {
	sqlConnection := GetDB()
	query := "SELECT name, applied_at FROM migrations ORDER BY applied_at DESC"
	rows, err := sqlConnection.Query(query)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var migrationsApplied []MigrationApplied

	for rows.Next() {
		var name string
		var appliedAt []uint8
		err := rows.Scan(&name, &appliedAt)
		if err != nil {
			log.Fatal(err)
		}
		migrationsApplied = append(migrationsApplied, MigrationApplied{Name: name, AppliedAt: appliedAt})
	}
	log.Println("All migrations applied: ", migrationsApplied)
	return migrationsApplied
}

func FetchLatestMigrationApplied() MigrationApplied {
	sqlConnection := GetDB()
	query := "SELECT name, applied_at FROM migrations ORDER BY applied_at DESC LIMIT 1"

	rows, err := sqlConnection.Query(query)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var name string
	var appliedAt []uint8
	for rows.Next() {

		err := rows.Scan(&name, &appliedAt)
		if err != nil {
			log.Fatal(err)
		}
		log.Println("Migration applied: ", name)
	}
	log.Println("All migrations applied")

	return MigrationApplied{Name: name, AppliedAt: appliedAt}
}

func FetchMigrationByName(name string) bool {
	sqlConnection := GetDB()
	query := "SELECT name, applied_at FROM migrations WHERE name = ?"
	rows, err := sqlConnection.Query(query, name)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	var exist bool
	for rows.Next() {
		exist = true
		break
	}
	if !exist {
		return false
	}
	return true
}

func RegisterMigrationApplied(name string) {
	sqlConnection := GetDB()
	query := "INSERT INTO migrations (name, applied_at) VALUES (?, ?)"
	_, err := sqlConnection.Exec(query, name, time.Now())
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Migration applied: ", name)
}

func DeleteMigrationApplied(name string) {
	sqlConnection := GetDB()
	query := "DELETE FROM migrations WHERE name = ?"
	_, err := sqlConnection.Exec(query, name)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Migration deleted: ", name)
}

func RollbackMigration(name string) {
	sqlConnection := GetDB()
	latestMigrationApplied := FetchLatestMigrationApplied()
	name = latestMigrationApplied.Name

	plugin, err := plugin.Open(fmt.Sprintf("%s/%s", migrationDir, name))
	if err != nil {
		log.Fatal(err)
	}
	downFunc, err := plugin.Lookup("Down")
	if err != nil {
		log.Fatal(err)
	}
	downFunc.(func(sqlConnection *sql.DB))(sqlConnection)
	DeleteMigrationApplied(name)
	log.Println("Migration rolled back: ", name)
}

func RunMigrationCLI() {
	rootCmd := &cobra.Command{
		Use: "migration",
		Run: func(cmd *cobra.Command, args []string) {
			log.Println("Migration started")
		},
	}

	createMigrationCmd := &cobra.Command{
		Use: "create",
		Run: func(cmd *cobra.Command, args []string) {
			createMigration(name)
		},
	}
	createMigrationCmd.Flags().StringVarP(&name, "name", "n", "", "Name of the migration (required)")
	if err := createMigrationCmd.MarkFlagRequired("name"); err != nil {
		log.Fatal(err)
	}

	buildAllMigrationsCmd := &cobra.Command{
		Use: "build",
		Run: func(cmd *cobra.Command, args []string) {
			buildAllMigrations()
		},
	}

	applyMigrationCmd := &cobra.Command{
		Use: "apply",
		Run: func(cmd *cobra.Command, args []string) {
			if err := InitializeDB(); err != nil {
				log.Fatal(err)
			}

			applyMigration()
		},
	}

	rollbackMigrationCmd := &cobra.Command{
		Use: "rollback",
		Run: func(cmd *cobra.Command, args []string) {
			if err := InitializeDB(); err != nil {
				log.Fatal(err)
			}

			RollbackMigration(name)
		},
	}

	rootCmd.AddCommand(createMigrationCmd)
	rootCmd.AddCommand(applyMigrationCmd)
	rootCmd.AddCommand(rollbackMigrationCmd)
	rootCmd.AddCommand(buildAllMigrationsCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
