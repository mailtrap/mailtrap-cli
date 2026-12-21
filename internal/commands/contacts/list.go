package contacts

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/mailtrap/mailtrap-cli/internal/client"
	"github.com/mailtrap/mailtrap-cli/internal/cmdutil"
	"github.com/mailtrap/mailtrap-cli/internal/config"
	"github.com/mailtrap/mailtrap-cli/internal/output"
	"github.com/spf13/cobra"
)

var contactsPage = output.Page{
	Items:      "data",
	Cursor:     []string{"pagination", "next_token"},
	CursorFlag: "token",
}

func NewCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		listID    int
		segmentID int
		status    string
		email     string
		perPage   int
		token     string
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List contacts, one page at a time",
		Long:  "List the account's contacts, one page at a time. Filters combine: a contact must match all of them.",
		RunE: func(cmd *cobra.Command, args []string) error {
			// The API ignores a blank filter, so an empty variable in a script
			// would list every contact instead of failing.
			if cmd.Flags().Changed("status") && strings.TrimSpace(status) == "" {
				return fmt.Errorf("--status must not be empty")
			}
			if cmd.Flags().Changed("email") && strings.TrimSpace(email) == "" {
				return fmt.Errorf("--email must not be empty")
			}

			c, err := f.NewClient()
			if err != nil {
				return err
			}

			if _, err := config.RequireAccountID(); err != nil {
				return err
			}

			// The token is a cursor, not a page number: the next page needs the
			// same filters and page size, so the next-page hint repeats them.
			query := url.Values{}
			var nextArgs []string
			if cmd.Flags().Changed("list-id") {
				query.Set("list_id", fmt.Sprintf("%d", listID))
				nextArgs = append(nextArgs, fmt.Sprintf("--list-id %d", listID))
			}
			if cmd.Flags().Changed("segment-id") {
				query.Set("segment_id", fmt.Sprintf("%d", segmentID))
				nextArgs = append(nextArgs, fmt.Sprintf("--segment-id %d", segmentID))
			}
			if cmd.Flags().Changed("status") {
				query.Set("status", status)
				nextArgs = append(nextArgs, "--status "+status)
			}
			if cmd.Flags().Changed("email") {
				query.Set("email", email)
				nextArgs = append(nextArgs, "--email "+shellQuote(email))
			}
			if cmd.Flags().Changed("per-page") {
				query.Set("per_page", fmt.Sprintf("%d", perPage))
				nextArgs = append(nextArgs, fmt.Sprintf("--per-page %d", perPage))
			}
			if cmd.Flags().Changed("token") {
				query.Set("token", token)
			}

			var resp json.RawMessage
			if err := c.Get(context.Background(), client.BaseGeneral, cmdutil.AccountPath("contacts"), query, &resp); err != nil {
				return err
			}

			page := contactsPage
			page.NextArgs = strings.Join(nextArgs, " ")

			return output.PrintPage(f.IOStreams.Out, cmdutil.GetOutputFormat(), resp, page, contactColumns)
		},
	}

	cmd.Flags().IntVar(&listID, "list-id", 0, "Filter by contact list ID")
	cmd.Flags().IntVar(&segmentID, "segment-id", 0, "Filter by contact segment ID (unsubscribed contacts included)")
	cmd.Flags().StringVar(&status, "status", "", "Filter by subscription status (subscribed|unsubscribed)")
	cmd.Flags().StringVar(&email, "email", "", "Filter by email (case-insensitive, matches anywhere in the email)")
	cmd.Flags().IntVar(&perPage, "per-page", 25, "Number of contacts per page (max 50)")
	cmd.Flags().StringVar(&token, "token", "", "Cursor for the next page (next_token from the previous response)")

	return cmd
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
