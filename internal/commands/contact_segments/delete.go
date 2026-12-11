package contact_segments

import (
	"context"
	"fmt"

	"github.com/mailtrap/mailtrap-cli/internal/client"
	"github.com/mailtrap/mailtrap-cli/internal/cmdutil"
	"github.com/mailtrap/mailtrap-cli/internal/config"
	"github.com/spf13/cobra"
)

func NewCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var segmentID string

	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a contact segment",
		Long:  "Delete a contact segment. Draft campaigns drop it from their audience. A segment used by a campaign that is scheduled, under review, queued or sending can't be deleted (API error 422).",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.RequireFlag("id", segmentID); err != nil {
				return err
			}

			c, err := f.NewClient()
			if err != nil {
				return err
			}

			_, err = config.RequireAccountID()
			if err != nil {
				return err
			}

			path := cmdutil.AccountPath("contacts", "segments", segmentID)

			if err := c.Delete(context.Background(), client.BaseGeneral, path, nil); err != nil {
				return err
			}

			fmt.Fprintln(f.IOStreams.Out, "Contact segment deleted successfully.")
			return nil
		},
	}

	cmd.Flags().StringVar(&segmentID, "id", "", "Contact segment ID (required)")

	return cmd
}
