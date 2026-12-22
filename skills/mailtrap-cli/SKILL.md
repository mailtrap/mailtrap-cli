# Mailtrap CLI Skill

The `mailtrap` CLI is the official command-line interface for the Mailtrap email platform.
It covers transactional/bulk email sending, sandboxes, domain management, templates,
contacts, email campaigns, webhooks, statistics, and account administration.

## Authentication

The CLI requires an API token. Set it via any of these (highest priority first):

1. `--api-token` flag on any command
2. `MAILTRAP_API_TOKEN` environment variable
3. `~/.mailtrap.yaml` config file (`api-token` key)

Most commands also require an account ID, set the same way (`--account-id`, `MAILTRAP_ACCOUNT_ID`, or `account-id` in config).

Run `mailtrap configure --api-token <token>` to auto-detect the account ID and save both to `~/.mailtrap.yaml`.

## Non-Interactive Mode

The CLI never prompts for input. All required values must be supplied as flags.
If a required flag is missing, the command exits with an error listing the missing flag.

## Output Formats

Use `-o` / `--output` (or the `MAILTRAP_OUTPUT` environment variable) to control output format:
- `table` (default) — human-readable table
- `json` — machine-readable JSON
- `text` — plain text

For scripting and piping, always use `--output json`. JSON output is the API response as returned: every field is kept, and empty values stay as `[]` / `null` rather than being dropped.

Table and text output show a summary and, for paginated lists, a `Next page: --<flag> <cursor>` footer. In JSON, paginated lists print the full response object instead of a bare array:

| Command | Items | Total | Next-page cursor → flag |
|---------|-------|-------|-------------------------|
| `contacts list` | `.data` | – | `.pagination.next_token` → `--token` (repeat the filters and `--per-page`) |
| `contact-segments list` | `.data` | – | `.pagination.next_token` → `--token` (repeat `--per-page`) |
| `inbound messages list` | `.data` | `.total_count` | `.last_id` → `--last-id` |
| `inbound threads list` | `.data` | `.total_count` | `.last_id` → `--last-id` |
| `email-logs list` | `.messages` | `.total_count` | `.next_page_cursor` → `--cursor` |
| `email-campaigns list` | `.data` | — | `.pagination.next_token` → `--token` |
| `subscription-topics list` | `.data` | — | `.pagination.next_token` → `--token` (repeat `--per-page`) |
| `templates list` | `.data` | — | `.pagination.next_token` → `--token` (repeat `--per-page`) |
| `tracking-opt-outs list` | `.data` | — | `.last_id` → `--last-id` |

A `null` cursor means there are no more pages. `contacts list` gives a cursor for every full page, so its next page can be empty. `suppressions list` and `messages list` return a bare array; pass the last item's `id` as `--last-id` for the next page.

## Key Conventions

- **Email address format**: `"email@example.com"` or `"Name <email@example.com>"`
- **Repeated flags**: flags like `--to`, `--cc`, `--bcc`, `--domain-ids` can be specified multiple times
- **Batch operations**: use `--file path/to/payload.json` with a JSON array of email objects
- **Config priority**: CLI flags > environment variables > config file
- **Exit codes**: 0 on success, 1 on error (with descriptive message). API errors print as `API error <status>: <message>`; see [error-codes.md](references/error-codes.md)
- **Naming**: sandboxes were formerly called inboxes, and domains were sending domains. A user asking about an "inbox" usually means a sandbox (`sandboxes`, `--sandbox-id`) unless they mean Email Inbound (`inbound`). API paths, JSON keys and token resource types keep the old names (`/inboxes`, `sending_domain_id`, `"inbox"`, `"sending_domain"`)
- **API base**: most requests go to `https://mailtrap.io/api/accounts/{account-id}/...`. Several groups do not and take no `--account-id`: `inbound` (`/api/inbound/...`), `company-info` (`/api/domains/{domain-id}/company_info`), `tracking-opt-outs` (`/api/tracking_opt_outs`), `email-campaigns` (`/api/email_campaigns`), `subscription-topics` (`/api/subscription_topics`) and `organizations` (`/api/organizations/...`). `send` and `sandbox-send` go to their own hosts entirely.

## Command Groups

| Group | Purpose | Reference |
|-------|---------|-----------|
| `send` | Transactional & bulk email sending | [sending.md](references/sending.md) |
| `domains` | Domain management | [domains.md](references/domains.md) |
| `company-info` | Domain company info for compliance verification | [domains.md](references/domains.md) |
| `templates` | Email template CRUD | [templates.md](references/templates.md) |
| `stats` | Aggregated sending statistics | [email-logs.md](references/email-logs.md) |
| `email-logs` | Individual email log lookup | [email-logs.md](references/email-logs.md) |
| `inbound` | Inbound email folders, inboxes, messages, threads & forward rules | [inbound.md](references/inbound.md) |
| `contacts` | Contact management & import/export | [contacts.md](references/contacts.md) |
| `contact-lists` | Contact list CRUD | [contacts.md](references/contacts.md) |
| `contact-segments` | Contact segment CRUD, with contact counts on `get` | [contacts.md](references/contacts.md) |
| `contact-fields` | Custom contact fields | [contacts.md](references/contacts.md) |
| `email-campaigns` | Email campaign CRUD, sending lifecycle & stats | [email-campaigns.md](references/email-campaigns.md) |
| `subscription-topics` | Subscription topics, and the topic fields on campaigns, contacts and suppressions | [subscription-topics.md](references/subscription-topics.md) |
| `sandbox-send` | Sending emails to a sandbox | [sandbox.md](references/sandbox.md) |
| `projects` | Sandbox project management | [sandbox.md](references/sandbox.md) |
| `sandboxes` | Sandbox management | [sandbox.md](references/sandbox.md) |
| `messages` | Sandbox message inspection | [sandbox.md](references/sandbox.md) |
| `attachments` | Sandbox attachment retrieval | [sandbox.md](references/sandbox.md) |
| `accounts` | Account listing | [accounts.md](references/accounts.md) |
| `account-access` | Account access management | [accounts.md](references/accounts.md) |
| `tokens` | API token management | [accounts.md](references/accounts.md) |
| `permissions` | Permission management | [accounts.md](references/accounts.md) |
| `billing` | Usage information | [accounts.md](references/accounts.md) |
| `organizations` | Sub-account management | [accounts.md](references/accounts.md) |
| `suppressions` | Suppression list management | [domains.md](references/domains.md) |
| `tracking-opt-outs` | Open and click tracking opt-outs | [domains.md](references/domains.md) |
| `webhooks` | Webhooks for sending, campaign, audit log & inbound events | [webhooks.md](references/webhooks.md) |

## Gotchas

- `sandbox-send` requires `--sandbox-id` — this is separate from the production `send` commands
- Batch commands require a `--file` flag pointing to a valid JSON file; they do not accept inline JSON
- Stats commands always require `--start-date` and `--end-date`
- `contact-segments update` sends only the flags given. `--conditions` replaces all conditions; `--conditions '[]'` removes them
- Message inspection commands (`messages html`, `messages raw`, etc.) require both `--sandbox-id` and `--id`
- The `configure` command validates the token against the API before saving
- Domain verification is handled through the Mailtrap web dashboard, not the CLI
- `organizations delete-sub-account` is permanent, and deleting the organization's last sub-account also deletes the organization. Confirm with the user first, and run `organizations list-sub-accounts --org-id <id>` to check it isn't the last one
