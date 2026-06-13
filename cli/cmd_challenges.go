package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) challengesCmd() *cobra.Command {
	var track string
	cmd := &cobra.Command{
		Use:   "challenges",
		Short: "List HackerRank challenges",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			var err error
			var challenges any
			if track != "" {
				a.progressf("fetching %d challenges in track %q...", n, track)
				chs, ferr := a.client.TrackChallenges(cmd.Context(), track, n)
				challenges = chs
				err = ferr
			} else {
				a.progressf("fetching %d challenges...", n)
				chs, ferr := a.client.Challenges(cmd.Context(), n)
				challenges = chs
				err = ferr
			}
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render(challenges)
		},
	}
	cmd.Flags().StringVar(&track, "track", "", "filter by track slug (e.g. algorithms, python, sql)")
	return cmd
}
