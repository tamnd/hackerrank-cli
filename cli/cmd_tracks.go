package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) tracksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tracks",
		Short: "List available HackerRank topic tracks",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a.progressf("fetching tracks...")
			tracks, err := a.client.Tracks(cmd.Context())
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(tracks, len(tracks))
		},
	}
	return cmd
}
