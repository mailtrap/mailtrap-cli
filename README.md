# Mailtrap CLI

[![CI](https://github.com/mailtrap/mailtrap-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/mailtrap/mailtrap-cli/actions/workflows/ci.yml)
[![Release](https://github.com/mailtrap/mailtrap-cli/actions/workflows/release.yml/badge.svg)](https://github.com/mailtrap/mailtrap-cli/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Command-line interface for the [Mailtrap](https://mailtrap.io) email delivery platform. Send transactional and bulk emails, manage sandboxes, contacts, templates, and more.

## Installation

### Homebrew (macOS / Linux)

```bash
brew install mailtrap/cli/mailtrap
```

### Download binary

Download the latest release from [GitHub Releases](https://github.com/mailtrap/mailtrap-cli/releases) and add it to your `PATH`.

### Go install

```bash
go install github.com/mailtrap/mailtrap-cli@latest
```

### Build from source

```bash
git clone https://github.com/mailtrap/mailtrap-cli.git
cd mailtrap-cli
make build
```

## Quick Start

### 1. Configure

```bash
mailtrap configure --api-token YOUR_TOKEN
```

This validates your token, detects your account ID, and saves both to `~/.mailtrap.yaml`.

You can also use environment variables:

```bash
export MAILTRAP_API_TOKEN=your-token
export MAILTRAP_ACCOUNT_ID=your-account-id
export MAILTRAP_OUTPUT=json  # table (default), json or text
```

### 2. Send an email

```bash
mailtrap send transactional \
  --from "you@yourdomain.com" \
  --to "recipient@example.com" \
  --subject "Hello" \
  --text "Hello from Mailtrap CLI"
```

## Usage

### Transactional & bulk sending

```bash
# Transactional (single)
mailtrap send transactional \
  --from "App <noreply@yourdomain.com>" \
  --to user@example.com \
  --subject 'Welcome!' \
  --html '<h1>Welcome</h1>'

# Bulk
mailtrap send bulk \
  --from "newsletter@yourdomain.com" \
  --to subscriber@example.com \
  --subject "Weekly Update" \
  --text "Here's what's new..."

# From a template (works for bulk and sandbox-send single too)
mailtrap send transactional \
  --from "App <noreply@yourdomain.com>" \
  --to user@example.com \
  --template-uuid b81aabcd-1a1e-41cf-91b6-eca0254b3d96 \
  --template-variables '{"user_name":"John"}'

# Batch (from JSON file)
mailtrap send batch-transactional --file emails.json
```

### Sandbox testing

```bash
# Send test email to a sandbox
mailtrap sandbox-send single \
  --sandbox-id 12345 \
  --from "test@example.com" \
  --to "recipient@example.com" \
  --subject "Test" \
  --text "Hello"

# Inspect messages
mailtrap messages list --sandbox-id 12345
mailtrap messages spam-score --sandbox-id 12345 --id 67890
```

### Manage resources

```bash
# Domains
mailtrap domains list
mailtrap domains create --name "yourdomain.com"
mailtrap domains update --id 123 --open-tracking --click-tracking --tracking-opt-out
mailtrap domains send-setup-instructions --id 123 --email "admin@yourdomain.com"

# Company info (required for domain compliance verification)
mailtrap company-info get --domain-id 123
mailtrap company-info create --domain-id 123 --name "Your Company" --address "123 Main St" \
  --city "San Francisco" --country US --zip-code 94105 --website-url "https://yourdomain.com"
mailtrap company-info update --domain-id 123 --city "New York" --zip-code 10001

# Suppressions (--include-topic-unsubscriptions needs a token that can read contacts; without it, topic rows are left out silently)
mailtrap suppressions list --email "bounced@example.com"
mailtrap suppressions list --include-topic-unsubscriptions
mailtrap suppressions create --email "bounced@example.com" --domain-id 123 --sending-stream transactional
mailtrap suppressions delete --id "2fe148b8-b019-431f-ab3f-107663fdf868"

# Tracking opt-outs
mailtrap tracking-opt-outs list
mailtrap tracking-opt-outs create --email "no-tracking@example.com" --domain-id 123
mailtrap tracking-opt-outs delete --id "0198f1c4-0c0f-7a1c-8b0e-3f5d2a1b4c6d"

# Templates
mailtrap templates list --per-page 20
mailtrap templates create --name "Welcome" --subject "Hello {{name}}" --body-html '<h1>Hi!</h1>'

# Webhooks
mailtrap webhooks list
mailtrap webhooks get --id 1
mailtrap webhooks create --url "https://example.com/hooks" --type email_sending --sending-stream transactional --event-types delivery,bounce
mailtrap webhooks update --id 1 --active=false --event-types delivery,bounce,unsubscribe
mailtrap webhooks delete --id 1

# Inbound (folders, inboxes, messages, threads, forward rules)
mailtrap inbound folders list
mailtrap inbound inboxes list --folder-id 90
mailtrap inbound messages list --inbox-id 735
mailtrap inbound messages reply --inbox-id 735 --id <MESSAGE_ID> --text "Thanks for reaching out!"
mailtrap inbound threads list --inbox-id 735
mailtrap inbound threads list --inbox-id 735 --search acme
mailtrap inbound forward-rules list --inbox-id 735
mailtrap inbound forward-rules create --inbox-id 735 --name "Copy billing mail to finance" \
  --conditions '[{"match_type":"sender","operator":"ends_with","value":"@billing.example.com"}]' \
  --destinations finance@example.com
mailtrap inbound forward-rules update --inbox-id 735 --id 7 --destinations finance@example.com,accounting@example.com
mailtrap inbound forward-rules delete --inbox-id 735 --id 7

# API tokens (--expires-at takes an ISO 8601 date-time or 'never'; omit it for the server default)
mailtrap tokens create --name "ci-token" --permissions '[{"resource_type":"account","resource_id":123,"access_level":100}]' --expires-at 2027-06-01T00:00:00Z
mailtrap tokens reset --id 42 --expires-at never

# Contacts
mailtrap contacts list --segment-id 12 --status subscribed
mailtrap contacts list --segment-id 12 --status subscribed --token <NEXT_TOKEN>
mailtrap contacts create --email "user@example.com" --first-name "John"
mailtrap contacts update --id <CONTACT_ID> \
  --subscription-topics '[{"subscription_topic_id":7,"domain_id":4321,"status":"unsubscribed"}]'
mailtrap contact-lists list
mailtrap contact-lists list --search news
mailtrap contact-fields create --name "Company" --data-type text --merge-tag "{{company}}"

# Contact segments (a contact matches when it matches every condition of at least one group)
mailtrap contact-segments list
mailtrap contact-segments create --name "Acme customers" \
  --conditions '[[{"name":"email","operator":"ends_with","value":"@acme.com"}]]'
mailtrap contact-segments get --id 12
mailtrap contact-segments update --id 12 --name "Acme contacts"
mailtrap contact-segments update --id 12 --conditions '[]'
mailtrap contact-segments delete --id 12

# Email campaigns
mailtrap email-campaigns list --search spring
mailtrap email-campaigns create --name "Spring Sale" --domain-id 4321 --from-local-part news --subject "Spring is here"
mailtrap email-campaigns update --id 4567 --body-html '<h1>Hi {{first_name}}!</h1><a href="__unsubscribe_url__">Unsubscribe</a>' --contact-list-ids 55,56
mailtrap email-campaigns update --id 4567 --clear-contact-lists
mailtrap email-campaigns update --id 4567 --subscription-topic-id 7
mailtrap email-campaigns schedule --id 4567 --datetime "2030-01-01T09:00:00Z"
mailtrap email-campaigns stats --id 4567 --start-date 2026-05-01 --end-date 2026-05-31

# Subscription topics
mailtrap subscription-topics list
mailtrap subscription-topics get --id 7

# Sandboxes & projects
mailtrap projects list
mailtrap sandboxes list
```

### Output formats

```bash
# Table (default)
mailtrap domains list

# JSON (for scripting)
mailtrap domains list --output json

# Text
mailtrap domains list --output text

# Set the default format for every command
export MAILTRAP_OUTPUT=json
```

With `--output json`, commands print the API response as returned. Paginated lists (`contacts list`, `contact-segments list`, `inbound messages list`, `inbound threads list`, `email-logs list`, `email-campaigns list`, `subscription-topics list`, `templates list`, `tracking-opt-outs list`) print the full response object, so the next-page cursor and, where the API provides one, the total count are available to scripts:

```bash
mailtrap inbound messages list --inbox-id 735 -o json | jq -r '.last_id // empty'
```

## Commands

| Group | Commands |
|-------|----------|
| **Sending** | `send transactional`, `send bulk`, `send batch-transactional`, `send batch-bulk` |
| **Sandbox Send** | `sandbox-send single`, `sandbox-send batch` |
| **Domains** | `domains list`, `domains get`, `domains create`, `domains update`, `domains delete`, `domains send-setup-instructions` |
| **Company Info** | `company-info get`, `company-info create`, `company-info update` |
| **Templates** | `templates list`, `templates get`, `templates create`, `templates update`, `templates delete` |
| **Suppressions** | `suppressions list`, `suppressions create`, `suppressions delete` |
| **Tracking Opt-outs** | `tracking-opt-outs list`, `tracking-opt-outs create`, `tracking-opt-outs delete` |
| **Webhooks** | `webhooks list`, `webhooks get`, `webhooks create`, `webhooks update`, `webhooks delete` |
| **Stats** | `stats get`, `stats by-domain`, `stats by-category`, `stats by-esp`, `stats by-date` |
| **Email Logs** | `email-logs list`, `email-logs get` |
| **Inbound** | `inbound folders list/get/create/update/delete`, `inbound inboxes list/get/create/update/delete`, `inbound messages list/get/delete/reply/reply-all/forward`, `inbound threads list/get/delete`, `inbound forward-rules list/get/create/update/delete` |
| **Contacts** | `contacts list`, `contacts get`, `contacts create`, `contacts update`, `contacts delete`, `contacts import`, `contacts export`, `contacts import-status`, `contacts export-status`, `contacts create-event` |
| **Contact Lists** | `contact-lists list`, `contact-lists get`, `contact-lists create`, `contact-lists update`, `contact-lists delete` |
| **Contact Segments** | `contact-segments list`, `contact-segments get`, `contact-segments create`, `contact-segments update`, `contact-segments delete` |
| **Contact Fields** | `contact-fields list`, `contact-fields get`, `contact-fields create`, `contact-fields update`, `contact-fields delete` |
| **Email Campaigns** | `email-campaigns list`, `email-campaigns get`, `email-campaigns create`, `email-campaigns update`, `email-campaigns delete`, `email-campaigns start`, `email-campaigns schedule`, `email-campaigns cancel`, `email-campaigns terminate`, `email-campaigns reset`, `email-campaigns stats` |
| **Subscription Topics** | `subscription-topics list`, `subscription-topics get` |
| **Projects** | `projects list`, `projects get`, `projects create`, `projects update`, `projects delete` |
| **Sandboxes** | `sandboxes list`, `sandboxes get`, `sandboxes create`, `sandboxes update`, `sandboxes delete`, `sandboxes clean`, `sandboxes mark-read`, `sandboxes reset-credentials`, `sandboxes toggle-email`, `sandboxes reset-email` |
| **Messages** | `messages list`, `messages get`, `messages update`, `messages delete`, `messages forward`, `messages spam-score`, `messages html-analysis`, `messages headers`, `messages html`, `messages text`, `messages source`, `messages raw`, `messages eml` |
| **Attachments** | `attachments list`, `attachments get` |
| **Accounts** | `accounts list` |
| **Account Access** | `account-access list`, `account-access remove` |
| **Permissions** | `permissions resources`, `permissions bulk-update` |
| **Tokens** | `tokens list`, `tokens get`, `tokens create [--expires-at]`, `tokens delete`, `tokens reset [--expires-at]` |
| **Billing** | `billing usage` |
| **Organizations** | `organizations list-sub-accounts`, `organizations create-sub-account`, `organizations delete-sub-account` |
| **Config** | `configure`, `completion [bash\|zsh\|fish\|powershell]` |

## Shell Completion

```bash
# Bash
mailtrap completion bash > /etc/bash_completion.d/mailtrap

# Zsh
mailtrap completion zsh > "${fpath[1]}/_mailtrap"

# Fish
mailtrap completion fish > ~/.config/fish/completions/mailtrap.fish
```

## Contributing

1. Fork the repo
2. Create a feature branch (`git checkout -b feature/my-feature`)
3. Commit your changes
4. Push and open a Pull Request

## License

[MIT](LICENSE)
