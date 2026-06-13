package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/zenodo-cli/zenodo"
)

func (a *App) recentCmd() *cobra.Command {
	var typFilter string
	cmd := &cobra.Command{
		Use:   "recent",
		Short: "Most recently uploaded records",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(10)
			opts := zenodo.ListOptions{
				Type:  typFilter,
				Limit: n,
			}
			a.progressf("fetching %d recent records...", n)
			records, err := a.client.Recent(cmd.Context(), opts)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(records, len(records))
		},
	}
	cmd.Flags().StringVar(&typFilter, "type", "", "resource type filter: dataset, software, publication, image, video, presentation, poster, other")
	return cmd
}

func (a *App) popularCmd() *cobra.Command {
	var typFilter string
	cmd := &cobra.Command{
		Use:   "popular",
		Short: "Most downloaded records",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(10)
			opts := zenodo.ListOptions{
				Type:  typFilter,
				Limit: n,
			}
			a.progressf("fetching %d popular records...", n)
			records, err := a.client.Popular(cmd.Context(), opts)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(records, len(records))
		},
	}
	cmd.Flags().StringVar(&typFilter, "type", "", "resource type filter: dataset, software, publication, image, video, presentation, poster, other")
	return cmd
}
