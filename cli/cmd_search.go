package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/zenodo-cli/zenodo"
)

func (a *App) searchCmd() *cobra.Command {
	var (
		typFilter string
		sort      string
	)
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search Zenodo records",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(10)
			opts := zenodo.SearchOptions{
				Query: args[0],
				Type:  typFilter,
				Sort:  sort,
				Limit: n,
			}
			a.progressf("searching for %q...", args[0])
			records, err := a.client.Search(cmd.Context(), opts)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(records, len(records))
		},
	}
	cmd.Flags().StringVar(&typFilter, "type", "", "resource type filter: dataset, software, publication, image, video, presentation, poster, other")
	cmd.Flags().StringVar(&sort, "sort", "bestmatch", "sort order: bestmatch, newest, mostdownloaded")
	return cmd
}
