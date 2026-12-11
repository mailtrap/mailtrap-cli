package contact_segments

import (
	"context"
	"errors"

	"github.com/mailtrap/mailtrap-cli/internal/client"
	"github.com/mailtrap/mailtrap-cli/internal/cmdutil"
	"github.com/mailtrap/mailtrap-cli/internal/config"
	"github.com/mailtrap/mailtrap-cli/internal/output"
	"github.com/spf13/cobra"
)

func NewCmdUpdate(f *cmdutil.Factory) *cobra.Command {
	var segmentID string
	var name string
	var conditions string
	var conditionsFile string

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a contact segment",
		Long:  "Update a contact segment. Only the flags you pass are sent; the rest stays as it is. The conditions are replaced as a whole, and --conditions '[]' removes them.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.RequireFlag("id", segmentID); err != nil {
				return err
			}

			// A key left out keeps its value on the server, so only set flags are sent.
			body := map[string]interface{}{}
			if cmd.Flags().Changed("name") {
				body["name"] = name
			}
			if conditionsChanged(cmd) {
				parsed, err := parseConditions(cmd, conditions, conditionsFile)
				if err != nil {
					return err
				}
				body["conditions"] = parsed
			}
			if len(body) == 0 {
				return errors.New("at least one of --name, --conditions or --conditions-file is required")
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

			var resp segmentResponse
			if err := c.Patch(context.Background(), client.BaseGeneral, path, body, &resp); err != nil {
				return err
			}

			format := cmdutil.GetOutputFormat()
			return output.Print(f.IOStreams.Out, format, resp.Data, segmentColumns)
		},
	}

	cmd.Flags().StringVar(&segmentID, "id", "", "Contact segment ID (required)")
	cmd.Flags().StringVar(&name, "name", "", "New contact segment name")
	addConditionsFlags(cmd, &conditions, &conditionsFile)

	return cmd
}
