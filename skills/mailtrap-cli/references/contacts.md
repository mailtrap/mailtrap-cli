# contacts

Detailed flag specifications for `mailtrap contacts`, `mailtrap contact-lists`, `mailtrap contact-segments`, and `mailtrap contact-fields` commands.

---

## contacts list

List the account's contacts, one page at a time. Filters combine: a contact must match all of them. Only the filters you pass are sent.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--list-id` | int | No | Only contacts in this contact list |
| `--segment-id` | int | No | Only contacts that match this contact segment, unsubscribed ones included (see `contact-segments`) |
| `--status` | string | No | Only contacts with this subscription status: `subscribed`, `unsubscribed` |
| `--email` | string | No | Only contacts whose email contains this text (case-insensitive) |
| `--per-page` | int | No | Number of contacts per page (default 25, max 50) |
| `--token` | string | No | Cursor for the next page, from `next_token` of the previous response |

The token is a cursor, not a page number, and there is no total count. The next page needs the same filters and page size, so the `Next page:` footer repeats them: `Next page: --token <cursor> --segment-id 12 --status subscribed`. An unknown `--status`, an unknown `--segment-id` or a malformed `--token` gets `API error 422` instead of being ignored. An empty `--status` or `--email` fails before the request is sent.

**Output:** Table of contacts with ID, email, status, and creation and update times (Unix milliseconds). With `--output json`, the full response object is printed: `.data` holds the contacts (with `list_ids` and `fields`) and `.pagination.next_token` the cursor of the next page, or `null` when a page comes back with fewer contacts than `--per-page`. A full page always gets a cursor and a `Next page:` footer, so the page after it can be empty.

```bash
mailtrap contacts list --segment-id 12 --status subscribed
mailtrap contacts list --segment-id 12 --status subscribed --token <NEXT_TOKEN>
mailtrap contacts list --email "@acme.com" -o json | jq -r '.pagination.next_token // empty'
```

---

## contacts get

Get a specific contact.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact ID |

**Output:** With `--output json`, the contact as the API returns it. `subscription_topics` holds the contact's subscription topic preferences, one `{subscription_topic_id, domain_id, status}` entry per topic and domain; it is `null` when they couldn't be read (retry), and absent on accounts without subscription topics. `create` and `update` return the same shape.

---

## contacts create

Create a new contact.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--email` | string | Yes | Contact email address |
| `--first-name` | string | No | First name |
| `--last-name` | string | No | Last name |
| `--list-ids` | int[] | No | List IDs to add the contact to |
| `--subscription-topics` | string | No | Subscription topic preferences as a JSON array (see below) |

`--subscription-topics` takes one entry per topic and domain: `subscription_topic_id` and `domain_id` (both required, from `subscription-topics list` and `domains list`) and `status` (`subscribed` or `unsubscribed`). Topic and domain pairs left out keep their status. On accounts without subscription topics the API rejects the flag with `422` ("are not available for this account"). If the contact is saved but its preferences are not, the API returns `503`; send them again with `contacts update`.

```bash
mailtrap contacts create --email user@example.com \
  --subscription-topics '[{"subscription_topic_id":7,"domain_id":4321,"status":"unsubscribed"}]'
```

---

## contacts update

Update an existing contact.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact ID |
| `--email` | string | No | New email address |
| `--first-name` | string | No | New first name |
| `--last-name` | string | No | New last name |
| `--list-ids-included` | int[] | No | List IDs to add the contact to |
| `--list-ids-excluded` | int[] | No | List IDs to remove the contact from |
| `--unsubscribed` | bool | No | Unsubscribe the contact (`--unsubscribed=false` subscribes it again) |
| `--subscription-topics` | string | No | Subscription topic preferences as a JSON array, as for `contacts create`; pairs left out keep their status |

Only supplied flags are updated; omitted fields remain unchanged. At least one flag besides `--id` is required, so a topic-only update needs just `--id` and `--subscription-topics`.

---

## contacts delete

Delete a contact.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact ID |

---

## contacts import

Import contacts from a JSON file.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--file` | string | Yes | Path to JSON file with contact data |

The file is posted as is. Lists are set per contact in the file: `list_ids_included` adds the contact to lists and `list_ids_excluded` removes it from them. Each contact may also carry `subscription_topics`, with the same entries as `contacts create --subscription-topics`:

```json
{"contacts": [{"email": "user@example.com", "list_ids_included": [55], "subscription_topics": [{"subscription_topic_id": 7, "domain_id": 4321, "status": "unsubscribed"}]}]}
```

---

## contacts export

Export contacts. Pass at least one of `--list-ids` or `--status`: the API refuses an export with no filter (`API error 422: filters invalid`).

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--list-ids` | int[] | No | Export only contacts in these lists |
| `--status` | string | No | Export only contacts with this subscription status: `subscribed`, `unsubscribed` |

---

## contacts import-status

Check the status of a contact import job.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Import job ID |

---

## contacts export-status

Check the status of a contact export job.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Export job ID |

---

## contacts create-event

Create a custom event for a contact (used for automation triggers).

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact ID |
| `--name` | string | Yes | Event name (max 255 characters) |
| `--params` | string | No | Event params as a JSON object |

---

## contact-lists list

List all contact lists.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--search` | string | No | Filter by name (case-insensitive, matches anywhere in the name) |

---

## contact-lists get

Get a specific contact list.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact list ID |

---

## contact-lists create

Create a new contact list.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--name` | string | Yes | List name |

---

## contact-lists update

Update a contact list.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact list ID |
| `--name` | string | Yes | New list name |

---

## contact-lists delete

Delete a contact list.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact list ID |

---

## contact-segments list

List the account's contact segments, one page at a time, oldest first.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--per-page` | int | No | Number of segments per page (default 50, max 100) |
| `--token` | int | No | Page number to retrieve (page-token pagination) |

**Output:** Table of segments with ID, name, conditions (as JSON), and creation and update times, followed by `Next page: --token N` when more pages exist (`Next page: --token N --per-page M` when `--per-page` was set). Contact counts are left out; use `contact-segments get` for them. With `--output json`, the full response object is printed: `.data` holds the segments and `.pagination.next_token` the next page (`null` on the last page).

---

## contact-segments get

Get a contact segment with its contact counts.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact segment ID |

**Output:** The segment with CONTACTS (every contact that matches the conditions, unsubscribed ones included) and SUBSCRIBED CONTACTS (the subscribed ones among them). A segment without conditions has both counts `0`. With `--output json`, the segment as the API returns it, with the counts in `.stats.contacts_count` and `.stats.subscribed_contacts_count`.

---

## contact-segments create

Create a contact segment.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--name` | string | Yes | Segment name, unique in the account |
| `--conditions` | string | No | Conditions as a JSON array of condition groups (see below) |
| `--conditions-file` | string | No | Path to a JSON file with the conditions (not with `--conditions`) |

Conditions are a list of groups, and each group a list of `{"name", "operator", "value"}` conditions. A contact matches when it matches every condition of at least one group. The CLI only checks that the input is a JSON array and sends it as given. The API answers an invalid name, operator or value with `API error 422` that says where it is (`conditions group 1, condition 2: ...`), and saves nothing. See the Contact Segments section of the API docs for the fields, operators and values. A segment created without conditions matches no contacts until an update adds them.

```bash
mailtrap contact-segments create --name "Acme customers" \
  --conditions '[[{"name":"email","operator":"ends_with","value":"@acme.com"}]]'
mailtrap contact-segments create --name "Engaged customers" --conditions-file conditions.json
```

Use the segment's ID in `contacts list --segment-id` and `email-campaigns create --contact-segment-ids`.

---

## contact-segments update

Update a contact segment.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact segment ID |
| `--name` | string | No | New segment name |
| `--conditions` | string | No | New conditions, replacing all of them; `'[]'` removes them |
| `--conditions-file` | string | No | Path to a JSON file with the new conditions (not with `--conditions`) |

Only supplied flags are sent; omitted ones remain unchanged, so `--name` alone keeps the conditions. At least one flag besides `--id` is required.

```bash
mailtrap contact-segments update --id 12 --name "Acme contacts"
mailtrap contact-segments update --id 12 --conditions '[]'
```

---

## contact-segments delete

Delete a contact segment.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact segment ID |

Draft campaigns drop the segment from their audience. A segment used by a campaign that is scheduled, under review, queued or sending can't be deleted: `API error 422: There must be no ongoing email campaigns using this contact segment.`

---

## contact-fields list

List all custom contact fields.

No additional flags.

---

## contact-fields get

Get a specific contact field.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact field ID |

---

## contact-fields create

Create a custom contact field.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--name` | string | Yes | Field name |
| `--data-type` | string | Yes | Data type: `text`, `integer`, `float`, `boolean`, `date` |
| `--merge-tag` | string | Yes | Merge tag for the field (e.g. `{{company}}`) |

---

## contact-fields update

Update a custom contact field.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact field ID |
| `--name` | string | No | New field name |
| `--merge-tag` | string | No | New merge tag |

The data type can't be changed.

---

## contact-fields delete

Delete a custom contact field.

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--id` | string | Yes | Contact field ID |
