package cmd

import (
	"bytes"
	"testing"
)

func TestEnvErrorsHaveNoScript(t *testing.T) {
	for _, args := range [][]string{{"--shell", "fish"}, {"extra"}} {
		command := newEnvCmd()
		var stdout, stderr bytes.Buffer
		command.SetOut(&stdout)
		command.SetErr(&stderr)
		command.SetArgs(args)
		if err := command.Execute(); err == nil {
			t.Fatal("argumentos inválidos aceitos")
		}
		if stdout.Len() != 0 {
			t.Fatalf("erro produziu stdout: %s", &stdout)
		}
	}
}
