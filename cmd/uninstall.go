package cmd

import (
	"fmt"

	"github.com/joseluisald/verman/internal/installer"
	"github.com/spf13/cobra"
)

func newUninstallCmd() *cobra.Command {
	var allowSelected bool
	command := &cobra.Command{
		Use:     "uninstall <linguagem> <versao>",
		Short:   "Remove uma versão instalada pelo Verman",
		Long:    "Remove somente a instalação informada e preserva a configuração global.",
		Example: "  verman uninstall node 22.11.0\n  verman uninstall node 22.11.0 --allow-selected",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := installer.Uninstall(cmd.Context(), args[0], args[1], allowSelected); err != nil {
				return err
			}
			if jsonMode(cmd) {
				return respond(cmd, map[string]any{"language": args[0], "version": args[1], "removed": true}, nil)
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "✔ %s %s removido.\n", args[0], args[1])
			return err
		},
	}
	command.Flags().BoolVar(&allowSelected, "allow-selected", false, "Permite remover uma versão selecionada globalmente, mantendo as configurações")
	return command
}

func init() { rootCmd.AddCommand(newUninstallCmd()) }
