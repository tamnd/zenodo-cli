package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) recordCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "record <id-or-doi>",
		Short: "Show a single Zenodo record by ID or DOI",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			arg := args[0]
			a.progressf("fetching record %s...", arg)
			rec, err := a.client.Record(cmd.Context(), arg)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render(rec)
		},
	}
}
