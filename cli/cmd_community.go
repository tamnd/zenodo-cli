package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/zenodo-cli/zenodo"
)

func (a *App) communityCmd() *cobra.Command {
	var sort string
	cmd := &cobra.Command{
		Use:   "community <slug>",
		Short: "Records in a Zenodo community",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			n := a.effectiveLimit(10)
			opts := zenodo.ListOptions{
				Sort:  sort,
				Limit: n,
			}
			a.progressf("fetching %d records from community %q...", n, slug)
			records, err := a.client.Community(cmd.Context(), slug, opts)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(records, len(records))
		},
	}
	cmd.Flags().StringVar(&sort, "sort", "bestmatch", "sort order: bestmatch, newest, mostdownloaded")
	return cmd
}
