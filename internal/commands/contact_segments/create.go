package contact_segments

import (
	"context"

	"github.com/mailtrap/mailtrap-cli/internal/client"
	"github.com/mailtrap/mailtrap-cli/internal/cmdutil"
	"github.com/mailtrap/mailtrap-cli/internal/config"
	"github.com/mailtrap/mailtrap-cli/internal/output"
	"github.com/spf13/cobra"
)

func NewCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var name string
	var conditions string
	var conditionsFile string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a contact segment",
		Long:  "Create a contact segment. Without --conditions or --conditions-file the segment has no conditions, and matches no contacts, until an update adds them.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.RequireFlag("name", name); err != nil {
				return err
			}

			body := map[string]interface{}{
				"name": name,
			}
			if conditionsChanged(cmd) {
				parsed, err := parseConditions(cmd, conditions, conditionsFile)
				if err != nil {
					return err
				}
				body["conditions"] = parsed
			}

			c, err := f.NewClient()
			if err != nil {
				return err
			}

			_, err = config.RequireAccountID()
			if err != nil {
				return err
			}

			path := cmdutil.AccountPath("contacts", "segments")

			var resp segmentResponse
			if err := c.Post(context.Background(), client.BaseGeneral, path, body, &resp); err != nil {
				return err
			}

			format := cmdutil.GetOutputFormat()
			return output.Print(f.IOStreams.Out, format, resp.Data, segmentColumns)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Contact segment name, unique in the account (required)")
	addConditionsFlags(cmd, &conditions, &conditionsFile)

	return cmd
}
