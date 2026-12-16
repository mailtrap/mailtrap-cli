package contact_segments

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/mailtrap/mailtrap-cli/internal/client"
	"github.com/mailtrap/mailtrap-cli/internal/cmdutil"
	"github.com/mailtrap/mailtrap-cli/internal/config"
	"github.com/mailtrap/mailtrap-cli/internal/output"
	"github.com/spf13/cobra"
)

// Only get returns the stats.
var segmentDetailColumns = slices.Concat(segmentColumns, []output.Column{
	{Header: "CONTACTS", Field: "contacts_count"},
	{Header: "SUBSCRIBED CONTACTS", Field: "subscribed_contacts_count"},
})

func NewCmdGet(f *cmdutil.Factory) *cobra.Command {
	var segmentID string

	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get a contact segment with its contact counts",
		Long:  "Get a contact segment with its contact counts. CONTACTS counts every contact that matches the conditions, unsubscribed ones included; SUBSCRIBED CONTACTS counts the subscribed ones among them.",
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

			var resp segmentResponse
			if err := c.Get(context.Background(), client.BaseGeneral, path, nil, &resp); err != nil {
				return err
			}

			format := cmdutil.GetOutputFormat()
			if format == output.FormatJSON {
				return output.Print(f.IOStreams.Out, format, resp.Data, segmentDetailColumns)
			}

			segment, err := withStats(resp.Data)
			if err != nil {
				return err
			}
			return output.Print(f.IOStreams.Out, format, segment, segmentDetailColumns)
		},
	}

	cmd.Flags().StringVar(&segmentID, "id", "", "Contact segment ID (required)")

	return cmd
}

// withStats copies the counts from the nested stats object to the top level of
// the segment, because table and text columns read top-level fields only.
func withStats(data json.RawMessage) (map[string]json.RawMessage, error) {
	var segment map[string]json.RawMessage
	if err := json.Unmarshal(data, &segment); err != nil {
		return nil, err
	}

	var stats map[string]json.RawMessage
	_ = json.Unmarshal(segment["stats"], &stats)
	segment["contacts_count"] = stats["contacts_count"]
	segment["subscribed_contacts_count"] = stats["subscribed_contacts_count"]
	return segment, nil
}
