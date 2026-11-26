package cmd

import (
	"github.com/joseluisald/verman/internal/application"
	"github.com/joseluisald/verman/internal/installer"
	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:     "install <linguagem> <versao>",
	Short:   "Instala uma versão de uma ferramenta",
	Example: "  verman install bun latest\n  verman install node lts --global",
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		lang := args[0]
		version := args[1]
		sink := commandEvents(cmd)
		global, _ := cmd.Flags().GetBool("global")
		if global {
			result, err := application.New().Select(cmd.Context(), application.SelectionRequest{
				Language: lang, Version: version,
			}, sink)
			if err != nil {
				return err
			}
			if !jsonMode(cmd) {
				return writeSelection(cmd.OutOrStdout(), result)
			}
			version = result.Version
		} else {
			resolved, err := installer.ResolveVersionEvents(cmd.Context(), lang, version, sink)
			if err != nil {
				return err
			}
			if err := installer.InstallWithEvents(cmd.Context(), lang, resolved, sink); err != nil {
				return err
			}
			version = resolved
		}
		if jsonMode(cmd) {
			meta, err := installer.ReadMetadata(lang, version)
			if err != nil {
				return err
			}
			return respond(cmd, meta, nil)
		}
		return nil
	},
}

func init() {
	installCmd.Flags().Bool("global", false, "Usa a versão como padrão em qualquer pasta da sua conta Windows")
	rootCmd.AddCommand(installCmd)
}
