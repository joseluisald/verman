package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/joseluisald/verman/internal/application"
	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/fault"
	"github.com/joseluisald/verman/internal/installer"
	"github.com/spf13/cobra"
)

func newOutdatedCmd() *cobra.Command {
	var refresh bool
	command := &cobra.Command{
		Use: "outdated [ferramenta]", Short: "Compara versões globais, instaladas e disponíveis", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if offline, _ := cmd.Flags().GetBool("offline"); offline && refresh {
				return fault.Usage("--offline não permite --refresh")
			}
			language := ""
			if len(args) != 0 {
				language = args[0]
			}
			rows, err := application.New().Updates(cmd.Context(), language, refresh)
			if err != nil {
				return err
			}
			if jsonMode(cmd) {
				return respond(cmd, rows, nil)
			}
			out := cmd.OutOrStdout()
			if len(rows) == 0 {
				_, err = fmt.Fprintln(out, "Nenhuma ferramenta com versão global.")
				return err
			}
			for _, row := range rows {
				if _, err := fmt.Fprintf(out, "%s | Global: %s | Instaladas: %s | Disponível: %s",
					row.Language, displayVersion(row.Current), displayVersion(strings.Join(row.Installed, ", ")), displayVersion(row.Latest)); err != nil {
					return err
				}
				if row.Language == "node" {
					fmt.Fprintf(out, " | LTS: %s", displayVersion(row.LTS))
				}
				if row.LatestUpdate {
					fmt.Fprint(out, " | Atualização disponível")
				}
				if _, err := fmt.Fprintln(out); err != nil {
					return err
				}
				for _, message := range []string{row.Warning, row.Error} {
					if message != "" {
						fmt.Fprintf(cmd.ErrOrStderr(), "%s: %s\n", row.Language, message)
					}
				}
			}
			return nil
		},
	}
	command.Flags().BoolVar(&refresh, "refresh", false, "Consulta a origem, mesmo com catálogo em cache")
	return command
}

func newUpdateCmd() *cobra.Command {
	var lts bool
	command := &cobra.Command{
		Use: "update <ferramenta>", Short: "Instala uma versão mais recente e a define como global", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			language := args[0]
			if lts && language != "node" {
				return fault.Usage("--lts está disponível somente para node")
			}
			cfg, err := config.LoadGlobalConfig()
			if err != nil {
				return err
			}
			if cfg.Tools[language] == "" {
				return fault.Usage("defina uma versão global de %s antes de atualizar", language)
			}
			service := application.New()
			rows, err := service.Updates(cmd.Context(), language, false)
			if err != nil {
				return err
			}
			row := rows[0]
			if row.Current == "" {
				return fault.Usage("defina uma versão global de %s antes de atualizar", language)
			}
			target := row.Latest
			if lts {
				target = row.LTS
			}
			if row.Warning != "" {
				fmt.Fprintln(cmd.ErrOrStderr(), "Aviso:", row.Warning)
			}
			if target == "" {
				return fmt.Errorf("nenhuma versão instalável encontrada no catálogo de %s", language)
			}
			if !installer.IsNewer(language, target, row.Current) {
				if jsonMode(cmd) {
					return respond(cmd, updateResponse{Status: row}, nil)
				}
				_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s %s: nenhuma versão mais recente no canal consultado.\n", language, row.Current)
				return err
			}
			result, err := service.Update(cmd.Context(), language, row.Current, target, commandEvents(cmd))
			if err == nil && jsonMode(cmd) {
				return respond(cmd, updateResponse{Status: row, Updated: true, Selection: &result}, nil)
			}
			return respondSelection(cmd, result, err)
		},
	}
	command.Flags().BoolVar(&lts, "lts", false, "Escolhe a versão LTS mais recente do Node")
	return command
}

type updateResponse struct {
	Status    application.UpdateStatus     `json:"status"`
	Updated   bool                         `json:"updated"`
	Selection *application.SelectionResult `json:"selection,omitempty"`
}

func newRollbackCmd() *cobra.Command {
	return &cobra.Command{
		Use: "rollback <ferramenta>", Short: "Volta à seleção global anterior já instalada", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := application.New().Rollback(cmd.Context(), args[0], "")
			return respondSelection(cmd, result, err)
		},
	}
}

func respondSelection(cmd *cobra.Command, result application.SelectionResult, err error) error {
	if err != nil {
		return err
	}
	if jsonMode(cmd) {
		return respond(cmd, result, nil)
	}
	return writeSelection(cmd.OutOrStdout(), result)
}

func newWhichCmd() *cobra.Command {
	return &cobra.Command{
		Use: "which <comando>", Short: "Mostra o executável no PATH e o plano do Verman", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			result, resolutionErr := application.New().Which(dir, args[0], os.Environ())
			if jsonMode(cmd) {
				return respond(cmd, result, resolutionErr)
			}
			if result.Command == "" {
				return resolutionErr
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "PATH: %s\n", displayVersion(result.PATHExecutable))
			if err := writeExternalExecutables(out, result.ExternalExecutables); err != nil {
				return err
			}
			if result.GlobalVersion != "" {
				fmt.Fprintf(out, "Seleção global: %s %s\n", result.Owner, result.GlobalVersion)
			}
			if result.Executable != "" {
				fmt.Fprintf(out, "Verman: %s\n", result.Executable)
				for _, argument := range result.Arguments {
					fmt.Fprintf(out, "  Argumento: %s\n", argument)
				}
			}
			if result.Detail != "" && resolutionErr == nil {
				fmt.Fprintln(out, result.Detail)
			}
			if _, err := fmt.Fprintln(out, "A busca considera o PATH deste processo. No PowerShell, Get-Command também mostra aliases e funções."); err != nil {
				return err
			}
			return resolutionErr
		},
	}
}

func newExportCmd() *cobra.Command {
	var output string
	command := &cobra.Command{
		Use: "export", Short: "Exporta as versões globais exatas em JSON", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := application.Export()
			if err != nil {
				return err
			}
			if output != "" {
				if err := application.WriteManifest(cmd.Context(), output, manifest); err != nil {
					return err
				}
			}
			if jsonMode(cmd) {
				return respond(cmd, manifest, nil)
			}
			if output != "" {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "Ambiente exportado para", output)
				return err
			}
			encoder := json.NewEncoder(cmd.OutOrStdout())
			encoder.SetIndent("", "  ")
			return encoder.Encode(manifest)
		},
	}
	command.Flags().StringVarP(&output, "output", "o", "", "Grava o JSON no arquivo informado, substituindo o conteúdo anterior")
	return command
}

func newImportCmd() *cobra.Command {
	var dryRun bool
	command := &cobra.Command{
		Use: "import <arquivo.json>", Short: "Recria seleções globais de um ambiente exportado", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := application.ReadManifest(args[0])
			if err != nil {
				return err
			}
			var plan application.ImportPlan
			if dryRun {
				plan, err = application.PreviewImport(manifest)
			} else {
				plan, err = application.New().Import(cmd.Context(), manifest, nil, commandEvents(cmd))
			}
			if err != nil {
				return err
			}
			if jsonMode(cmd) {
				return respond(cmd, plan, nil)
			}
			if !dryRun {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "Ambiente importado. Confira as versões com verman global.")
				return err
			}
			if len(plan.Entries) == 0 {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "O arquivo não define versões globais.")
				return err
			}
			for _, entry := range plan.Entries {
				action := "baixar e definir como global"
				if entry.Installed {
					action = "definir como global"
					if entry.Current == entry.Version {
						action = "manter"
					}
				}
				if entry.Problem != "" {
					action = entry.Problem
				}
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s: %s → %s (%s)\n", entry.Language, displayVersion(entry.Current), entry.Version, action); err != nil {
					return err
				}
			}
			return nil
		},
	}
	command.Flags().BoolVar(&dryRun, "dry-run", false, "Mostra as mudanças e dependências previstas sem instalar nem gravar")
	return command
}

func displayVersion(value string) string {
	if value == "" {
		return "—"
	}
	return value
}

func init() {
	rootCmd.AddCommand(newOutdatedCmd(), newUpdateCmd(), newRollbackCmd(), newWhichCmd(), newExportCmd(), newImportCmd())
}
