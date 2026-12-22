package contact_segments

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/mailtrap/mailtrap-cli/internal/client"
	"github.com/mailtrap/mailtrap-cli/internal/cmdutil"
	"github.com/mailtrap/mailtrap-cli/internal/config"
	"github.com/mailtrap/mailtrap-cli/internal/output"
	"github.com/spf13/cobra"
)

// segmentResponse keeps the segment as raw JSON so --output json prints every
// field, including the conditions as the API returned them.
type segmentResponse struct {
	Data json.RawMessage `json:"data"`
}

var segmentColumns = []output.Column{
	{Header: "ID", Field: "id"},
	{Header: "NAME", Field: "name"},
	{Header: "CONDITIONS", Field: "conditions"},
	{Header: "CREATED AT", Field: "created_at"},
	{Header: "UPDATED AT", Field: "updated_at"},
}

var segmentsPage = output.Page{
	Items:      "data",
	Cursor:     []string{"pagination", "next_token"},
	CursorFlag: "token",
}

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		perPage int
		token   int
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List contact segments, one page at a time",
		Long:  "List the account's contact segments, one page at a time, oldest first. Contact counts are left out; get a single segment for them.",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := f.NewClient()
			if err != nil {
				return err
			}

			if _, err := config.RequireAccountID(); err != nil {
				return err
			}

			query := url.Values{}
			page := segmentsPage
			if cmd.Flags().Changed("per-page") {
				query.Set("per_page", fmt.Sprintf("%d", perPage))
				// Without per_page the API reads the next token at its default page size.
				page.NextArgs = fmt.Sprintf("--per-page %d", perPage)
			}
			if cmd.Flags().Changed("token") {
				query.Set("token", fmt.Sprintf("%d", token))
			}

			var resp json.RawMessage
			if err := c.Get(context.Background(), client.BaseGeneral, cmdutil.AccountPath("contacts", "segments"), query, &resp); err != nil {
				return err
			}

			return output.PrintPage(f.IOStreams.Out, cmdutil.GetOutputFormat(), resp, page, segmentColumns)
		},
	}

	cmd.Flags().IntVar(&perPage, "per-page", 50, "Number of segments per page (max 100)")
	cmd.Flags().IntVar(&token, "token", 0, "Page number to retrieve (page-token pagination)")

	return cmd
}
