package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"go.kenn.io/agentsview/internal/config"
	"go.kenn.io/agentsview/internal/promptset"
)

func newPromptsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "prompts",
		Short: "Inspect and edit sealed Insights prompt overrides",
		Long: "List, read, override, reset, verify, and restore the sealed Insights prompt store. " +
			"Overrides live under the data directory in prompts/ and never replace locked JSON schemas, evidence-ref rules, or score-contract sentences.",
		Example: "  agentsview prompts list\n" +
			"  agentsview prompts get insight.agent_analysis\n" +
			"  agentsview prompts set insight.agent_analysis --text 'Focus on review comments.'\n" +
			"  agentsview prompts verify",
		GroupID:      groupMeta,
		SilenceUsage: true,
		Args:         cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	cmd.AddCommand(
		newPromptsListCommand(),
		newPromptsGetCommand(),
		newPromptsSetCommand(),
		newPromptsResetCommand(),
		newPromptsVerifyCommand(),
		newPromptsHistoryCommand(),
	)
	return cmd
}

func promptStoreFromCommand(cmd *cobra.Command) (*promptset.Store, error) {
	cfg, err := config.LoadPFlagsFor(cmd.Flags(), config.ScopeLocal)
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}
	return promptset.Open(cfg.DataDir), nil
}

func newPromptsListCommand() *cobra.Command {
	return &cobra.Command{
		Use:          "list",
		Short:        "List effective Insights prompts",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := promptStoreFromCommand(cmd)
			if err != nil {
				return err
			}
			set := store.Load()
			if !set.Health().Healthy {
				fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", set.Health().Warning)
			}
			for _, item := range set.List() {
				state := "default"
				if item.Overridden {
					state = "override"
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\n", item.ID, state)
			}
			return nil
		},
	}
}

func newPromptsGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:          "get <id>",
		Short:        "Print one effective Insights prompt",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := promptStoreFromCommand(cmd)
			if err != nil {
				return err
			}
			item, err := store.Load().Get(args[0])
			if err != nil {
				return err
			}
			_, err = io.WriteString(cmd.OutOrStdout(), item.Text)
			if err == nil && !strings.HasSuffix(item.Text, "\n") {
				_, err = io.WriteString(cmd.OutOrStdout(), "\n")
			}
			return err
		},
	}
}

func newPromptsSetCommand() *cobra.Command {
	var text string
	cmd := &cobra.Command{
		Use:          "set <id>",
		Short:        "Seal an Insights prompt override",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if text == "" {
				body, err := io.ReadAll(cmd.InOrStdin())
				if err != nil {
					return err
				}
				text = string(body)
			}
			store, err := promptStoreFromCommand(cmd)
			if err != nil {
				return err
			}
			return store.Set(args[0], text)
		},
	}
	cmd.Flags().StringVar(&text, "text", "", "Replacement prompt text")
	return cmd
}

func newPromptsResetCommand() *cobra.Command {
	return &cobra.Command{
		Use:          "reset [id]",
		Short:        "Remove one prompt override, or all overrides",
		Args:         cobra.MaximumNArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := promptStoreFromCommand(cmd)
			if err != nil {
				return err
			}
			id := ""
			if len(args) == 1 {
				id = args[0]
			}
			return store.Reset(id)
		},
	}
}

func newPromptsVerifyCommand() *cobra.Command {
	return &cobra.Command{
		Use:          "verify",
		Short:        "Check prompt-store integrity",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := promptStoreFromCommand(cmd)
			if err != nil {
				return err
			}
			health := store.Load().Health()
			if !health.Healthy {
				fmt.Fprintf(cmd.ErrOrStderr(), "unhealthy: %s\n", health.Warning)
				return withExitCode(errors.New("prompt store is unhealthy"), 1)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "healthy: %d override(s)\n", health.OverrideCount)
			return nil
		},
	}
}

func newPromptsHistoryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "history",
		Short:        "List or restore sealed prompt-store history",
		Long:         "List previously sealed prompt-store envelopes, or restore one by file name.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := promptStoreFromCommand(cmd)
			if err != nil {
				return err
			}
			entries, err := store.History()
			if err != nil {
				return err
			}
			for _, entry := range entries {
				fmt.Fprintln(cmd.OutOrStdout(), entry.Name)
			}
			return nil
		},
	}
	cmd.AddCommand(&cobra.Command{
		Use:          "restore <name>",
		Short:        "Restore a previously sealed prompt store",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := promptStoreFromCommand(cmd)
			if err != nil {
				return err
			}
			return store.Restore(args[0])
		},
	})
	return cmd
}
