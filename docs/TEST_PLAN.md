# Mailtrap CLI — Integration Test Plan

## Overview

This document defines a comprehensive integration test plan that tests every CLI command against the **real Mailtrap API**. Tests verify actual HTTP responses, correct output formatting, and end-to-end workflows.

## Prerequisites

### 1. Configuration

Tests read credentials from `~/.mailtrap.yaml`:

```yaml
api-token: <your-mailtrap-api-token>
```

The `.mailtrap.yaml` file is in `.gitignore` — **never commit credentials**.

You can also set an environment variable instead:
```bash
export MAILTRAP_API_TOKEN=your-token
```

### 2. Setup

Before running integration tests, ensure you have:
- A Mailtrap account with API access
- A verified **domain** for transactional/bulk send tests
- At least one **project** with a **sandbox** for sandbox tests
- Note down your **sandbox ID** for sandbox send tests

### 3. Build the CLI

```bash
make build
# or
go build -o mailtrap .
```

---

## Known API Response Shapes

These were discovered during integration testing and are important for correct implementation:

| Endpoint | Response Shape | Notes |
|----------|---------------|-------|
| `GET /sending_domains` | `{"data": [...]}` | Wrapped in `data` key — **not** a flat array |
| `GET /email_logs` | `{"messages": [...], "total_count": N, "next_page_cursor": "..."}` | Paginated with cursor |
| `GET /billing/usage` | `{"billing": {...}, "testing": {...}, "sending": {...}}` | Nested object, not array |
| `GET /stats` | Requires `start_date` param | Returns error without it |
| `GET /api_tokens` | `{"errors": "Access forbidden"}` | May require admin-level token |
| `GET /contacts` | `{"data": [...], "pagination": {...}}` | Cursor pagination: `token` is an opaque string, no total; filters `list_id`, `segment_id`, `status`, `email` |
| `GET /suppressions` | `[...]` | Flat array |
| `GET /templates` | `{"data": [...], "pagination": {...}}` | Page-token pagination, no total |
| `GET /api/subscription_topics` | `{"data": [...], "pagination": {...}}` | Token-scoped (no account ID); page-token pagination, no total; `403` with an empty body on accounts without subscription topics |
| `GET /contacts/lists` | `[...]` | Flat array |
| `GET /contacts/segments` | `{"data": [...], "pagination": {...}}` | Page-token pagination, no total; `GET /contacts/segments/{id}` adds `stats` |
| `GET /contacts/fields` | `[...]` | Flat array |
| `GET /account_accesses` | `[...]` | Flat array |
| `GET /permissions/resources` | `[...]` | Flat array |
| `GET /projects` | `[...]` | Flat array |
| `GET /inboxes` | `[...]` | Flat array |

---

## Test Execution

### Running All Integration Tests

```bash
# Build and run all commands, checking exit codes and output
./docs/run_integration_tests.sh

# Or test individual commands manually (see sections below)
```

### Test Categories

Tests are organized by endpoint group. Each test specifies:
- **Command** — the exact CLI invocation
- **Expected** — what to check in the output
- **Cleanup** — any resources to delete after

---

## 1. Accounts

| # | Test | Command | Expected |
|---|------|---------|----------|
| 1.1 | List accounts | `mailtrap accounts list` | Table with ID, NAME columns; contains account name |
| 1.2 | List accounts (JSON) | `mailtrap accounts list --output json` | Valid JSON array with `id`, `name`, `access_levels` fields |

## 2. Email Sending (Transactional/Bulk)

**Note:** Requires a verified domain.

| # | Test | Command | Expected |
|---|------|---------|----------|
| 2.1 | Send transactional | `mailtrap send transactional --from you@yourdomain.com --to recipient@example.com --subject "CLI Test" --text "Hello"` | Success with message IDs |
| 2.2 | Send bulk | `mailtrap send bulk --from you@yourdomain.com --to recipient@example.com --subject "Bulk CLI Test" --text "Hello"` | Success |
| 2.3 | Send with named from | `mailtrap send transactional --from "CLI Test <you@yourdomain.com>" --to recipient@example.com --subject "Named" --text "Hi"` | Success, `from.name` populated |
| 2.4 | Batch transactional | `mailtrap send batch-transactional --from you@yourdomain.com --to recipient@example.com --subject "Batch" --text "Hi"` | Success |
| 2.5 | Batch bulk | `mailtrap send batch-bulk --from you@yourdomain.com --to recipient@example.com --subject "Batch Bulk" --text "Hi"` | Success |
| 2.6 | Missing flags | `mailtrap send transactional` | Error: required flags |
| 2.7 | JSON output | `mailtrap send transactional --from you@yourdomain.com --to recipient@example.com --subject "JSON" --text "Hi" --output json` | Valid JSON |
| 2.8 | Send from template | `mailtrap send transactional --from you@yourdomain.com --to recipient@example.com --template-uuid <TEMPLATE_UUID> --template-variables '{"user_name":"John"}'` | Success; delivered email has the template's subject and `John` substituted. Repeat with `send bulk` |
| 2.9 | Template with subject | `mailtrap send transactional --from you@yourdomain.com --to recipient@example.com --template-uuid <TEMPLATE_UUID> --subject "X"` | Error: `--subject cannot be used with --template-uuid` |

## 3. Domains

**Note:** The API returns `{"data": [...]}` — the CLI may need a fix to unwrap this.

| # | Test | Command | Expected |
|---|------|---------|----------|
| 3.1 | List domains | `mailtrap domains list` | Table with domain entries |
| 3.2 | Get domain | `mailtrap domains get --id <DOMAIN_ID>` | Single domain details |
| 3.3 | Create domain | `mailtrap domains create --name "test-integration.example.com"` | New domain in output |
| 3.4 | Delete domain | `mailtrap domains delete --id <NEW_ID>` | Success message |
| 3.5 | Get missing ID | `mailtrap domains get` | Error: `--id is required` |

## 4. Templates

| # | Test | Command | Expected |
|---|------|---------|----------|
| 4.1 | List templates | `mailtrap templates list` | Table with template entries |
| 4.2 | List templates (JSON) | `mailtrap templates list --output json` | Valid JSON object with `data` and `pagination` |
| 4.3 | Get template | `mailtrap templates get --id <TEMPLATE_ID>` | Single template details |
| 4.4 | Create template | `mailtrap templates create --name "test-tpl" --subject "Test" --body-text "body"` | New template in output (flat request body, category defaults to `General`) |
| 4.5 | Update template | `mailtrap templates update --id <NEW_ID> --name "test-tpl-updated"` | Updated template |
| 4.6 | Delete template | `mailtrap templates delete --id <NEW_ID>` | Success message |
| 4.7 | Get missing ID | `mailtrap templates get` | Error: `--id is required` |
| 4.8 | Next page keeps page size | Create `test-tpl-a` and `test-tpl-b` as in 4.4, run `mailtrap templates list --per-page 1`, then run the `Next page:` hint | Hint is `--token 2 --per-page 1`; it prints one template that is not on the first page |

**Cleanup:** Delete the templates created in 4.4 and 4.8.

## 5. Suppressions

| # | Test | Command | Expected |
|---|------|---------|----------|
| 5.1 | List suppressions | `mailtrap suppressions list` | Table with suppression entries (may be empty) |
| 5.2 | Delete suppression | `mailtrap suppressions delete --id <SUPP_ID>` | Success message |
| 5.3 | Delete missing ID | `mailtrap suppressions delete` | Error: `--id is required` |

## 6. Stats

**Note:** Stats endpoint requires `--start-date` parameter.

| # | Test | Command | Expected |
|---|------|---------|----------|
| 6.1 | Get stats | `mailtrap stats get --start-date 2025-01-01` | Stats data |
| 6.2 | Stats by domain | `mailtrap stats by-domain --start-date 2025-01-01` | Domain-grouped stats |
| 6.3 | Stats by category | `mailtrap stats by-category --start-date 2025-01-01` | Category-grouped stats |
| 6.4 | Stats by ESP | `mailtrap stats by-esp --start-date 2025-01-01` | ESP-grouped stats |
| 6.5 | Stats by date | `mailtrap stats by-date --start-date 2025-01-01` | Date-grouped stats |
| 6.6 | Stats JSON | `mailtrap stats get --start-date 2025-01-01 --output json` | Valid JSON |

## 7. Email Logs

**Note:** API returns `{"messages": [...], "total_count": N, "next_page_cursor": "..."}` — CLI correctly unwraps the `messages` key.

| # | Test | Command | Expected |
|---|------|---------|----------|
| 7.1 | List email logs | `mailtrap email-logs list` | Table with log entries |
| 7.2 | Get email log | `mailtrap email-logs get --id <LOG_ID>` | Single log details |
| 7.3 | List JSON | `mailtrap email-logs list --output json` | Valid JSON |
| 7.4 | Get missing ID | `mailtrap email-logs get` | Error: `--id is required` |

## 8. Contact Lists

| # | Test | Command | Expected |
|---|------|---------|----------|
| 8.1 | List contact lists | `mailtrap contact-lists list` | Table with list entries |
| 8.2 | Get contact list | `mailtrap contact-lists get --id <LIST_ID>` | Single list details |
| 8.3 | Create contact list | `mailtrap contact-lists create --name "test-list"` | New list in output |
| 8.4 | Update contact list | `mailtrap contact-lists update --id <NEW_ID> --name "test-list-updated"` | Updated list |
| 8.5 | Delete contact list | `mailtrap contact-lists delete --id <NEW_ID>` | Success message |
| 8.6 | Get missing ID | `mailtrap contact-lists get` | Error: `--id is required` |

**Cleanup:** Delete created list.

## 9. Contact Fields

| # | Test | Command | Expected |
|---|------|---------|----------|
| 9.1 | List contact fields | `mailtrap contact-fields list` | Table with field entries |
| 9.2 | Get contact field | `mailtrap contact-fields get --id <FIELD_ID>` | Single field details |
| 9.3 | Create contact field | `mailtrap contact-fields create --name "test-field" --data-type text --merge-tag "{{test_field}}"` | New field in output |
| 9.4 | Update contact field | `mailtrap contact-fields update --id <NEW_ID> --name "test-field-updated"` | Updated field |
| 9.5 | Delete contact field | `mailtrap contact-fields delete --id <NEW_ID>` | Success message |
| 9.6 | Get missing ID | `mailtrap contact-fields get` | Error: `--id is required` |

**Cleanup:** Delete created field.

## 10. Contacts

| # | Test | Command | Expected |
|---|------|---------|----------|
| 10.1 | Create contact | `mailtrap contacts create --email "test@integration.com"` | New contact in output |
| 10.2 | Get contact | `mailtrap contacts get --id <CONTACT_ID>` | Single contact details |
| 10.3 | Update contact | `mailtrap contacts update --id <CONTACT_ID> --first-name "Test"` | Updated contact; email unchanged |
| 10.4 | List contacts | `mailtrap contacts list` | Table with ID, EMAIL, STATUS, CREATED_AT, UPDATED_AT; `Next page: --token <cursor>` when the page is full (25 contacts) |
| 10.5 | Import contacts | `mailtrap contacts import --file contacts.csv` | Import initiated |
| 10.6 | Import status | `mailtrap contacts import-status --id <IMPORT_ID>` | Status details |
| 10.7 | Export contacts | `mailtrap contacts export --status subscribed` | Export initiated |
| 10.8 | Export status | `mailtrap contacts export-status --id <EXPORT_ID>` | Status details |
| 10.9 | Create event | `mailtrap contacts create-event --id <CONTACT_ID> --name "purchase"` | Event created |
| 10.10 | Delete contact | `mailtrap contacts delete --id <CONTACT_ID>` | Success message |
| 10.11 | Update without flags | `mailtrap contacts update --id <CONTACT_ID>` | Error: `at least one attribute flag is required`; no request sent |
| 10.12 | Invalid email | `mailtrap contacts create --email "not-an-email"` | `Error: API error 422: email is invalid` |
| 10.13 | List contacts (JSON) | `mailtrap contacts list --output json` | Valid JSON object with `data` and `pagination`; `pagination.next_token` is a string or `null` |
| 10.14 | Filter contacts | `mailtrap contacts list --list-id <LIST_ID> --status subscribed --email "@example.com"` | Only subscribed contacts of that list whose email contains `@example.com` |
| 10.15 | Next page keeps filters | `mailtrap contacts list --status subscribed --per-page 1`, then run the `Next page:` hint | Hint is `--token <cursor> --status subscribed --per-page 1`; it prints one other subscribed contact |
| 10.16 | Invalid status filter | `mailtrap contacts list --status active` | `Error: API error 422: status must be one of: subscribed, unsubscribed` |
| 10.17 | Empty filter | `mailtrap contacts list --status ""` | Error: `--status must not be empty`; no request sent |
| 10.18 | Full last page | `mailtrap contacts list --list-id <LIST_ID> --per-page <LIST_SIZE>`, then run the `Next page:` hint | The first page has every contact of the list and a hint; the hint prints only the table header, with no `Next page:` line |

**Cleanup:** Delete created contact.

## 11. Projects (Sandbox)

| # | Test | Command | Expected |
|---|------|---------|----------|
| 11.1 | List projects | `mailtrap projects list` | Table with existing projects |
| 11.2 | Get project | `mailtrap projects get --id <PROJECT_ID>` | Single project details |
| 11.3 | Create project | `mailtrap projects create --name "integration-test"` | New project in output |
| 11.4 | Update project | `mailtrap projects update --id <NEW_ID> --name "integration-test-updated"` | Updated name in output |
| 11.5 | Delete project | `mailtrap projects delete --id <NEW_ID>` | Success message |
| 11.6 | Get missing ID | `mailtrap projects get` | Error: `--id is required` |

**Cleanup:** Delete any created test project.

## 12. Sandboxes

| # | Test | Command | Expected |
|---|------|---------|----------|
| 12.1 | List sandboxes | `mailtrap sandboxes list` | Table with sandbox entries |
| 12.2 | Get sandbox | `mailtrap sandboxes get --id <SANDBOX_ID>` | Single sandbox details |
| 12.3 | Create sandbox | `mailtrap sandboxes create --project-id <PROJECT_ID> --name "test-sandbox"` | New sandbox in output |
| 12.4 | Update sandbox | `mailtrap sandboxes update --id <NEW_ID> --name "test-sandbox-updated"` | Updated name |
| 12.5 | Mark read | `mailtrap sandboxes mark-read --id <SANDBOX_ID>` | Success message |
| 12.6 | Reset credentials | `mailtrap sandboxes reset-credentials --id <NEW_ID>` | Success/new credentials |
| 12.7 | Toggle email username | `mailtrap sandboxes toggle-email --id <NEW_ID>` | Toggled response |
| 12.8 | Reset email username | `mailtrap sandboxes reset-email --id <NEW_ID>` | Reset response |
| 12.9 | Clean sandbox | `mailtrap sandboxes clean --id <NEW_ID>` | Success message |
| 12.10 | Delete sandbox | `mailtrap sandboxes delete --id <NEW_ID>` | Success message |
| 12.11 | Get missing ID | `mailtrap sandboxes get` | Error: `--id is required` |

**Cleanup:** Delete test sandbox.

## 13. Sandbox Send

| # | Test | Command | Expected |
|---|------|---------|----------|
| 13.1 | Send single | `mailtrap sandbox-send single --sandbox-id <SANDBOX_ID> --from test@example.com --to recipient@example.com --subject "Integration Test" --text "Hello from CLI"` | Success response with message ID |
| 13.2 | Send batch | `mailtrap sandbox-send batch --sandbox-id <SANDBOX_ID> --from test@example.com --to recipient@example.com --subject "Batch Test" --text "Batch hello"` | Success response |
| 13.3 | Missing flags | `mailtrap sandbox-send single` | Error: required flags |

**Verification:** After 13.1, run `mailtrap messages list --sandbox-id <SANDBOX_ID>` to confirm the message appears.

## 14. Messages (Sandbox)

Prerequisite: Send a test email to the sandbox first (test 13.1).

| # | Test | Command | Expected |
|---|------|---------|----------|
| 14.1 | List messages | `mailtrap messages list --sandbox-id <SANDBOX_ID>` | Table with message entries |
| 14.2 | List messages (JSON) | `mailtrap messages list --sandbox-id <SANDBOX_ID> --output json` | Valid JSON array |
| 14.3 | Get message | `mailtrap messages get --sandbox-id <SANDBOX_ID> --id <MSG_ID>` | Single message details |
| 14.4 | Update message | `mailtrap messages update --sandbox-id <SANDBOX_ID> --id <MSG_ID> --is-read true` | Updated message |
| 14.5 | Spam score | `mailtrap messages spam-score --sandbox-id <SANDBOX_ID> --id <MSG_ID>` | Spam score data |
| 14.6 | HTML analysis | `mailtrap messages html-analysis --sandbox-id <SANDBOX_ID> --id <MSG_ID>` | Analysis data |
| 14.7 | Headers | `mailtrap messages headers --sandbox-id <SANDBOX_ID> --id <MSG_ID>` | Email headers |
| 14.8 | HTML body | `mailtrap messages html --sandbox-id <SANDBOX_ID> --id <MSG_ID>` | Raw HTML content |
| 14.9 | Text body | `mailtrap messages text --sandbox-id <SANDBOX_ID> --id <MSG_ID>` | Raw text content |
| 14.10 | Source | `mailtrap messages source --sandbox-id <SANDBOX_ID> --id <MSG_ID>` | Raw source |
| 14.11 | Raw | `mailtrap messages raw --sandbox-id <SANDBOX_ID> --id <MSG_ID>` | Raw message |
| 14.12 | EML | `mailtrap messages eml --sandbox-id <SANDBOX_ID> --id <MSG_ID>` | EML format |
| 14.13 | Forward | `mailtrap messages forward --sandbox-id <SANDBOX_ID> --id <MSG_ID> --email forward@example.com` | Success |
| 14.14 | Delete message | `mailtrap messages delete --sandbox-id <SANDBOX_ID> --id <MSG_ID>` | Success message |
| 14.15 | Missing sandbox-id | `mailtrap messages list` | Error: `--sandbox-id is required` |
| 14.16 | Missing id | `mailtrap messages get --sandbox-id <SANDBOX_ID>` | Error: `--id is required` |

## 15. Attachments (Sandbox)

Prerequisite: Send an email with an attachment to the sandbox.

| # | Test | Command | Expected |
|---|------|---------|----------|
| 15.1 | List attachments | `mailtrap attachments list --sandbox-id <SANDBOX_ID> --message-id <MSG_ID>` | Table with attachments |
| 15.2 | Get attachment | `mailtrap attachments get --sandbox-id <SANDBOX_ID> --message-id <MSG_ID> --id <ATT_ID>` | Attachment details |
| 15.3 | Missing flags | `mailtrap attachments list` | Error: required flags |

## 16. Account Access

| # | Test | Command | Expected |
|---|------|---------|----------|
| 16.1 | List account accesses | `mailtrap account-access list` | Table with access entries (may be empty) |
| 16.2 | Remove access | `mailtrap account-access remove --id <ACCESS_ID>` | Success message |
| 16.3 | Remove missing ID | `mailtrap account-access remove` | Error: `--id is required` |

## 17. Permissions

| # | Test | Command | Expected |
|---|------|---------|----------|
| 17.1 | List resources | `mailtrap permissions resources` | Table with resource entries |
| 17.2 | Bulk update | `mailtrap permissions bulk-update --access-id <ID> --permissions '...'` | Updated permissions |
| 17.3 | Missing flags | `mailtrap permissions bulk-update` | Error: required flags |

## 18. Tokens

**Note:** Token management may require admin-level API token (got "Access forbidden" during testing).

| # | Test | Command | Expected |
|---|------|---------|----------|
| 18.1 | List tokens | `mailtrap tokens list` | Table with tokens (may require admin token) |
| 18.2 | Get token | `mailtrap tokens get --id <TOKEN_ID>` | Token details |
| 18.3 | Create token | `mailtrap tokens create --name "test-token" --permissions '[{"resource_type":"account","resource_id":<ACCOUNT_ID>,"access_level":100}]'` | New token |
| 18.4 | Reset token | `mailtrap tokens reset --id <NEW_ID>` | New token value |
| 18.5 | Delete token | `mailtrap tokens delete --id <NEW_ID>` | Success message |
| 18.6 | Get missing ID | `mailtrap tokens get` | Error: `--id is required` |

**Cleanup:** Delete created token.

## 19. Billing

| # | Test | Command | Expected |
|---|------|---------|----------|
| 19.1 | Get usage | `mailtrap billing usage` | Usage data (billing, testing, sending sections) |
| 19.2 | Get usage (JSON) | `mailtrap billing usage --output json` | Valid JSON with nested objects |

## 20. Organizations

| # | Test | Command | Expected |
|---|------|---------|----------|
| 20.1 | List sub-accounts | `mailtrap organizations list-sub-accounts --org-id <ORG_ID>` | Table with sub-accounts |
| 20.2 | Create sub-account | `mailtrap organizations create-sub-account --org-id <ORG_ID> --name "test-sub"` | New sub-account |
| 20.3 | Missing name | `mailtrap organizations create-sub-account --org-id <ORG_ID>` | Error: `--name is required` |
| 20.4 | Delete sub-account | `mailtrap organizations delete-sub-account --org-id <ORG_ID> --sub-account-id <NEW_ID>` | Success message; repeated call returns 404 |
| 20.5 | Delete with a list of IDs | `mailtrap organizations delete-sub-account --org-id <ORG_ID> --sub-account-id 12347,12348` | Error: `invalid argument`; nothing deleted |

**Caution:** Creating sub-accounts may have billing implications. Deleting a sub-account is permanent and removes all of its data; deleting the organization's last sub-account also deletes the organization. Only delete the sub-account created in 20.2.

## 21. Configure

| # | Test | Command | Expected |
|---|------|---------|----------|
| 21.1 | Configure with token | `mailtrap configure --api-token test-token-123` | Config saved message |
| 21.2 | Configure without token | `mailtrap configure` | Error or prompts for token |

## 22. Inbound

**Note:** `inbound` commands take no `--account-id` (requests go to `/api/inbound/...`). Folder/inbox lists are bare arrays; message/thread lists return `{"data": [...], "total_count": N, "last_id": "..."}`; forward-rule responses are wrapped in `{"data": ...}`; reply/forward return `{"message_ids": [...]}`. Reply/reply-all/forward send real email.

| # | Test | Command | Expected |
|---|------|---------|----------|
| 22.1 | List folders | `mailtrap inbound folders list` | Table with folder entries |
| 22.2 | Create folder | `mailtrap inbound folders create --name "Support"` | New folder in output |
| 22.3 | Get folder | `mailtrap inbound folders get --id <FOLDER_ID>` | Single folder details |
| 22.4 | Update folder | `mailtrap inbound folders update --id <FOLDER_ID> --name "Renamed"` | Updated folder |
| 22.5 | Folder missing ID | `mailtrap inbound folders get` | Error: `--id is required` |
| 22.6 | List inboxes | `mailtrap inbound inboxes list --folder-id <FOLDER_ID>` | Table with inbox entries |
| 22.7 | Create inbox | `mailtrap inbound inboxes create --folder-id <FOLDER_ID> --name "Support inbox"` | New inbox in output |
| 22.8 | Get inbox | `mailtrap inbound inboxes get --folder-id <FOLDER_ID> --id <INBOX_ID>` | Single inbox details |
| 22.9 | Inbox missing folder-id | `mailtrap inbound inboxes list` | Error: `--folder-id is required` |
| 22.10 | List messages | `mailtrap inbound messages list --inbox-id <INBOX_ID>` | Table with message entries |
| 22.11 | List messages (page) | `mailtrap inbound messages list --inbox-id <INBOX_ID> --last-id <LAST_ID>` | Next page |
| 22.12 | Get message | `mailtrap inbound messages get --inbox-id <INBOX_ID> --id <MESSAGE_ID>` | Message with body |
| 22.13 | Reply | `mailtrap inbound messages reply --inbox-id <INBOX_ID> --id <MESSAGE_ID> --text "Thanks"` | Message IDs of the sent reply |
| 22.14 | Forward | `mailtrap inbound messages forward --inbox-id <INBOX_ID> --id <MESSAGE_ID> --to a@b.com` | Message IDs of the forward |
| 22.15 | Forward missing to | `mailtrap inbound messages forward --inbox-id <INBOX_ID> --id <MESSAGE_ID>` | Error: `--to is required` |
| 22.16 | List threads | `mailtrap inbound threads list --inbox-id <INBOX_ID>` | Table with thread entries |
| 22.17 | Get thread | `mailtrap inbound threads get --inbox-id <INBOX_ID> --id <THREAD_ID>` | Thread with messages |
| 22.18 | Delete message | `mailtrap inbound messages delete --inbox-id <INBOX_ID> --id <MESSAGE_ID>` | Success message |
| 22.19 | Search threads | `mailtrap inbound threads list --inbox-id <INBOX_ID> --search acme` | Only matching threads |
| 22.20 | Search threads (page) | `mailtrap inbound threads list --inbox-id <INBOX_ID> --search acme --last-id <LAST_ID>` | Next page of the filtered list |
| 22.21 | Create forward rule | `mailtrap inbound forward-rules create --inbox-id <INBOX_ID> --name "Copy to team" --destinations team@example.com` | New rule |
| 22.22 | Create rule with conditions | `mailtrap inbound forward-rules create --inbox-id <INBOX_ID> --name "Billing" --conditions '[{"match_type":"sender","operator":"ends_with","value":"@billing.example.com"}]' --destinations finance@example.com` | Rule with the condition |
| 22.23 | Invalid condition | `mailtrap inbound forward-rules create --inbox-id <INBOX_ID> --name "Bad" --conditions '[{"match_type":"subject","operator":"equal","value":"x"}]'` | Validation error |
| 22.24 | List forward rules | `mailtrap inbound forward-rules list --inbox-id <INBOX_ID>` | Table with ID, NAME, CONDITIONS, DESTINATIONS, UPDATED AT |
| 22.25 | Get forward rule | `mailtrap inbound forward-rules get --inbox-id <INBOX_ID> --id <RULE_ID>` | Single rule details |
| 22.26 | Update rule destinations | `mailtrap inbound forward-rules update --inbox-id <INBOX_ID> --id <RULE_ID> --destinations a@example.com,b@example.com` | Destinations replaced |
| 22.27 | Forward outcomes | Send mail to the inbox, then `mailtrap inbound messages get --inbox-id <INBOX_ID> --id <MESSAGE_ID> --output json` | `forwards` populated |
| 22.28 | Thread delivery | `mailtrap inbound threads get --inbox-id <INBOX_ID> --id <THREAD_ID> --output json` after a reply | Sent messages carry `delivery`; received messages carry `forwards` |
| 22.29 | Delete forward rule | `mailtrap inbound forward-rules delete --inbox-id <INBOX_ID> --id <RULE_ID>` | Success message |
| 22.30 | Forward rule missing ID | `mailtrap inbound forward-rules get --inbox-id <INBOX_ID>` | Error: `--id is required` |

**Cleanup:** Delete created forward rules, inbox and folder (`inbound forward-rules delete`, `inbound inboxes delete`, `inbound folders delete`).

## 23. Subscription Topics

**Note:** `subscription-topics` commands take no `--account-id` (requests go to `/api/subscription_topics`). Run 23.1–23.12 on an account with subscription topics, two domains, a topic for every domain and a topic for one domain, and 23.13–23.17 on an account without them. Topics are created in the Mailtrap app.

| # | Test | Command | Expected |
|---|------|---------|----------|
| 23.1 | List topics | `mailtrap subscription-topics list` | Table with ID, NAME, DESCRIPTION, DOMAIN ID, CREATED AT; DOMAIN ID empty for the every-domain topic |
| 23.2 | List topics (JSON) | `mailtrap subscription-topics list --output json` | Valid JSON object with `data` and `pagination` |
| 23.3 | Next page keeps page size | `mailtrap subscription-topics list --per-page 1`, then run the `Next page:` hint | Hint is `--token 2 --per-page 1`; it prints the other topic |
| 23.4 | Get topic | `mailtrap subscription-topics get --id <TOPIC_ID>` | Single topic with an empty DELETED AT |
| 23.5 | Get deleted topic | Delete a topic in the app, then `mailtrap subscription-topics get --id <DELETED_TOPIC_ID>` | Topic with DELETED AT set; it is gone from 23.1 |
| 23.6 | Get missing ID | `mailtrap subscription-topics get` | Error: `required flag(s) "id" not set` |
| 23.7 | Campaign with topic | `mailtrap email-campaigns create --name "topic-test" --domain-id <DOMAIN_ID> --from-local-part news --subject "Hi" --subscription-topic-id <TOPIC_ID>` | TOPIC ID column shows the topic; `email-campaigns get --id <NEW_ID> -o json` has `subscription_topic_id` |
| 23.8 | Campaign with uncovered topic | `mailtrap email-campaigns update --id <NEW_ID> --subscription-topic-id <OTHER_DOMAIN_TOPIC_ID>` | `API error 422`, campaign unchanged |
| 23.9 | Contact topic preferences | `mailtrap contacts update --id <CONTACT_ID> --subscription-topics '[{"subscription_topic_id":<TOPIC_ID>,"domain_id":<DOMAIN_ID>,"status":"unsubscribed"}]' -o json` | `subscription_topics` lists the topic as `unsubscribed` on that domain and `subscribed` on the other |
| 23.10 | Invalid topic entry | `mailtrap contacts update --id <CONTACT_ID> --subscription-topics '[{"subscription_topic_id":<TOPIC_ID>,"status":"unsubscribed"}]'` | Error: `entry 1: domain_id must be greater than 0`; no request sent |
| 23.11 | Import with topics | `mailtrap contacts import --file contacts.json` with a contact carrying `subscription_topics` | Import completes; `contacts get` shows the preference |
| 23.12 | Topic unsubscriptions | `mailtrap suppressions list --include-topic-unsubscriptions` after 23.9 | A `topic unsubscription` row with TOPIC_ID and DOMAIN_NAME; without the flag, or with a token limited to one domain, the row is absent |
| 23.13 | Topics off: list | `mailtrap subscription-topics list` | `API error 403` |
| 23.14 | Topics off: campaign | `mailtrap email-campaigns create ... --subscription-topic-id 1` | Campaign saved; TOPIC ID empty |
| 23.15 | Topics off: contact read | `mailtrap contacts get --id <CONTACT_ID> -o json` | No `subscription_topics` key, no error |
| 23.16 | Topics off: contact write | `mailtrap contacts update --id <CONTACT_ID> --subscription-topics '[{"subscription_topic_id":1,"domain_id":<DOMAIN_ID>,"status":"subscribed"}]'` | `API error 422: subscription_topics are not available for this account` |
| 23.17 | Topics off: suppressions | `mailtrap suppressions list --include-topic-unsubscriptions` | No `topic unsubscription` rows |

**Cleanup:** Delete the campaign created in 23.7 and the contacts imported in 23.11.

## 24. Contact Segments

**Note:** Needs a contact list `<LIST_ID>` with a few contacts, one of them unsubscribed.

| # | Test | Command | Expected |
|---|------|---------|----------|
| 24.1 | Create segment | `mailtrap contact-segments create --name "test-segment" --conditions '[[{"name":"list_ids","operator":"equal","value":[<LIST_ID>]}]]'` | New segment; CONDITIONS shows the condition |
| 24.2 | List segments | `mailtrap contact-segments list` | Table with ID, NAME, CONDITIONS, CREATED AT, UPDATED AT; contains `test-segment` |
| 24.3 | List segments (JSON) | `mailtrap contact-segments list --output json` | Valid JSON object with `data` and `pagination`; no `stats` |
| 24.4 | Get segment | `mailtrap contact-segments get --id <SEGMENT_ID>` | CONTACTS is the number of contacts in the list, SUBSCRIBED CONTACTS one less |
| 24.5 | Contacts of the segment | `mailtrap contacts list --segment-id <SEGMENT_ID>` | The list's contacts, the unsubscribed one included; with `--status subscribed` it is left out |
| 24.6 | Rename only | `mailtrap contact-segments update --id <SEGMENT_ID> --name "test-segment-renamed"` | New name; CONDITIONS unchanged |
| 24.7 | Clear conditions | `mailtrap contact-segments update --id <SEGMENT_ID> --conditions '[]'` | CONDITIONS is `[]`; `get` shows both counts `0` |
| 24.8 | Conditions from file | `mailtrap contact-segments update --id <SEGMENT_ID> --conditions-file conditions.json` | CONDITIONS matches the file |
| 24.9 | Invalid condition | `mailtrap contact-segments create --name "bad-segment" --conditions '[[{"name":"email","operator":"after","value":"x"}]]'` | `Error: API error 422: conditions group 1, condition 1: ...`; no segment created |
| 24.10 | Duplicate name | `mailtrap contact-segments create --name "test-segment-renamed"` | `Error: API error 422: name has already been taken` |
| 24.11 | Conditions not an array | `mailtrap contact-segments update --id <SEGMENT_ID> --conditions null` | `Error: invalid --conditions: must be a JSON array`; no request sent |
| 24.12 | Update without flags | `mailtrap contact-segments update --id <SEGMENT_ID>` | Error: `at least one of --name, --conditions or --conditions-file is required` |
| 24.13 | Delete segment | `mailtrap contact-segments delete --id <SEGMENT_ID>` | Success message; `get` then gives `API error 404` |
| 24.14 | Get missing ID | `mailtrap contact-segments get` | Error: `--id is required` |

---

## Discovered Bugs / Issues

| # | Severity | Status | Description |
|---|----------|--------|-------------|
| B1 | **High** | FIXED | `domains list` — API returns `{"data": [...]}`, added `domainListResponse` wrapper struct. Also updated `Domain` fields to match API (`domain_name`, `dns_verified`, `compliance_status`). |
| B2 | **Medium** | FIXED | `email-logs list` — API returns `{"messages": [...], "total_count": N}`, added `emailLogListResponse` wrapper struct. Also updated `EmailLog` fields to match API (`message_id`, `from`, `to`). |
| B3 | **Medium** | FIXED | `contacts list` returned 404 – the Mailtrap API had no `GET /contacts` endpoint. The API now has one, and `contacts list` uses it. |
| B4 | **Low** | NOT A BUG | `tokens list` returns "Access forbidden" — this is an API permission issue requiring an admin-level token, not a CLI bug. The error message is surfaced correctly. |
| B5 | **Low** | NOT A BUG | `stats get` requires `--start-date` — already enforced via `cobra.MarkFlagRequired("start-date")`. The CLI shows a clear error when omitted. |
| B6 | **High** | FIXED | `tokens create` — request body was wrapped in an `api_token` key (`{"api_token": {"name": ..., "resources": [...]}}`), but the API expects a flat body (`{"name": ..., "resources": [...]}`). Removed the wrapper in `tokens/create.go`. |
| B7 | **High** | FIXED | `contact-fields create` — the `--merge-tag` flag was missing entirely. The Mailtrap API requires `merge_tag` when creating a contact field, but the CLI only accepted `--name` and `--data-type`. Added `--merge-tag` flag, validation, and included `merge_tag` in the POST body. |

---

## Test Execution Order (Recommended)

Run tests in dependency order so earlier tests create resources needed by later ones:

1. **Accounts** (read-only, validates API access)
2. **Sending** (transactional/bulk — requires verified domain)
3. **Domains** (CRUD)
4. **Templates** (CRUD)
5. **Suppressions** (list/delete)
6. **Stats** (requires start-date)
7. **Email Logs** (list/get)
8. **Contact Lists** (CRUD)
9. **Contact Fields** (CRUD)
10. **Contacts** (CRUD)
11. **Projects** (CRUD — creates project for sandbox tests)
12. **Sandboxes** (CRUD — creates a sandbox for sandbox send/message tests)
13. **Sandbox Send** (sends email to sandbox for message tests)
14. **Messages** (all subcommands on the sent message)
15. **Attachments** (requires message with attachment)
16. **Account Access** (read-only)
17. **Permissions** (read/update)
18. **Tokens** (CRUD — may need admin token)
19. **Billing** (read-only)
20. **Organizations** (read-only, skip create/delete unless safe – delete only the sub-account created in 20.2)
21. **Configure** (local config only)
22. **Inbound** (CRUD for folders/inboxes/forward rules; messages/threads need received mail)
23. **Subscription Topics** (read-only topics; campaign, contact and suppression topic fields on accounts with and without topics)
24. **Contact Segments** (CRUD; needs a contact list with contacts)

---

## Summary

| Category | Endpoints | Test Cases |
|----------|-----------|------------|
| Accounts | 1 | 2 |
| Sending | 5 | 7 |
| Domains | 4 | 5 |
| Templates | 5 | 7 |
| Suppressions | 2 | 3 |
| Stats | 5 | 6 |
| Email Logs | 2 | 4 |
| Contact Lists | 5 | 6 |
| Contact Fields | 5 | 6 |
| Contacts | 10 | 18 |
| Projects | 5 | 6 |
| Sandboxes | 10 | 11 |
| Sandbox Send | 2 | 3 |
| Messages | 14 | 16 |
| Attachments | 2 | 3 |
| Account Access | 2 | 3 |
| Permissions | 2 | 3 |
| Tokens | 5 | 6 |
| Billing | 1 | 2 |
| Organizations | 3 | 5 |
| Configure | 1 | 2 |
| Inbound | 24 | 30 |
| Subscription Topics | 2 | 17 |
| Contact Segments | 5 | 14 |
| **Total** | **~122** | **~178** |
