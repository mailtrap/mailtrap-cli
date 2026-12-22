package contact_segments_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mailtrap/mailtrap-cli/internal/client"
	"github.com/mailtrap/mailtrap-cli/internal/cmdutil"
	"github.com/mailtrap/mailtrap-cli/internal/commands/contact_segments"
	"github.com/mailtrap/mailtrap-cli/internal/config"
	"github.com/spf13/viper"
)

func setupTest(handler http.HandlerFunc) (*cmdutil.Factory, *bytes.Buffer, func()) {
	server := httptest.NewServer(handler)
	c := client.New("test-token")
	c.SetBaseURL(client.BaseGeneral, server.URL)
	buf := &bytes.Buffer{}
	f := &cmdutil.Factory{
		Config: func() *config.Config {
			return &config.Config{APIToken: "test-token", AccountID: "123"}
		},
		IOStreams: &cmdutil.IOStreams{
			Out:    buf,
			ErrOut: &bytes.Buffer{},
		},
		ClientOverride: c,
	}
	viper.Set("api-token", "test-token")
	viper.Set("account-id", "123")
	viper.Set("output", "table")
	return f, buf, func() {
		server.Close()
		viper.Reset()
	}
}

// conditions mixes the value types the API takes: a string, a number, null and
// the nested conditions of a campaign event.
const conditions = `[[{"name":"fields.company","operator":"ci_contain","value":"acme"},` +
	`{"name":"email","operator":"ends_with","value":"@acme.com"}],` +
	`[{"name":"contact_events","operator":"nested_contain","value":[` +
	`{"name":"event_type","operator":"equal","value":"open"},` +
	`{"name":"campaign_id","operator":"optional_equal","value":null},` +
	`{"name":"created_at","operator":"within_last_day","value":30}]}]]`

const segment = `{"id":12,"name":"Engaged Acme customers","conditions":` + conditions + `,` +
	`"created_at":"2026-11-20T10:15:30.123Z","updated_at":"2026-11-21T08:02:11.456Z"}`

const segmentWithStats = `{"id":12,"name":"Engaged Acme customers","conditions":` + conditions + `,` +
	`"created_at":"2026-11-20T10:15:30.123Z","updated_at":"2026-11-21T08:02:11.456Z",` +
	`"stats":{"contacts_count":340,"subscribed_contacts_count":310}}`

const listBody = `{"data":[` + segment + `,` +
	`{"id":13,"name":"Spring sale audience","conditions":[],"created_at":"2026-11-21T09:40:05.789Z","updated_at":"2026-11-21T09:40:05.789Z"}],` +
	`"pagination":{"token":1,"prev_token":null,"next_token":2,"first_url":"https://mailtrap.io/api/contacts/segments?token=1",` +
	`"prev_url":null,"current_url":"https://mailtrap.io/api/contacts/segments?token=1","next_url":"https://mailtrap.io/api/contacts/segments?token=2"}}`

func run(t *testing.T, f *cmdutil.Factory, buf *bytes.Buffer, args ...string) {
	t.Helper()

	cmd := contact_segments.NewCmdContactSegments(f)
	cmd.SetArgs(args)
	cmd.SetOut(buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func expectError(t *testing.T, args []string, want string) {
	t.Helper()

	f, _, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		t.Error("unexpected request")
	})
	defer cleanup()

	cmd := contact_segments.NewCmdContactSegments(f)
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("expected error containing %q, got: %v", want, err)
	}
}

// readBody returns the request body, so a test can compare it byte for byte.
func readBody(t *testing.T, r *http.Request) string {
	t.Helper()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("failed to read request body: %v", err)
	}
	return string(body)
}

func assertJSONEqual(t *testing.T, got, want string) {
	t.Helper()

	var g, w interface{}
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, got)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, want)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("JSON mismatch\nwant: %s\ngot:  %s", want, got)
	}
}

func TestContactSegmentsList(t *testing.T) {
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/api/accounts/123/contacts/segments" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("expected no query, got %q", r.URL.RawQuery)
		}
		if r.Header.Get("Api-Token") != "test-token" {
			t.Errorf("expected Api-Token header 'test-token', got %q", r.Header.Get("Api-Token"))
		}

		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, listBody)
	})
	defer cleanup()

	run(t, f, buf, "list")

	output := buf.String()
	for _, want := range []string{"CONDITIONS", "Engaged Acme customers", `"operator":"ends_with"`, "Spring sale audience", "[]", "2026-11-21T08:02:11.456Z", "Next page: --token 2"} {
		if !strings.Contains(output, want) {
			t.Errorf("expected output to contain %q, got:\n%s", want, output)
		}
	}
}

func TestContactSegmentsListJSON(t *testing.T) {
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, listBody)
	})
	defer cleanup()

	viper.Set("output", "json")

	run(t, f, buf, "list")

	assertJSONEqual(t, buf.String(), listBody)
}

func TestContactSegmentsListQuery(t *testing.T) {
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "per_page=20&token=2" {
			t.Errorf("expected per_page=20&token=2, got %q", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, listBody)
	})
	defer cleanup()

	run(t, f, buf, "list", "--per-page", "20", "--token", "2")
}

func TestContactSegmentsListNextPageRunsWithSamePerPage(t *testing.T) {
	var requests []string
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, listBody)
	})
	defer cleanup()

	run(t, f, buf, "list", "--per-page", "1")

	_, hint, found := strings.Cut(buf.String(), "Next page: ")
	if !found {
		t.Fatalf("expected next page footer, got:\n%s", buf.String())
	}

	run(t, f, buf, append([]string{"list"}, strings.Fields(hint)...)...)

	if want := []string{"per_page=1", "per_page=1&token=2"}; !reflect.DeepEqual(requests, want) {
		t.Errorf("expected queries %v, got %v", want, requests)
	}
}

func TestContactSegmentsGet(t *testing.T) {
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/api/accounts/123/contacts/segments/12" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":`+segmentWithStats+`}`)
	})
	defer cleanup()

	run(t, f, buf, "get", "--id", "12")

	output := buf.String()
	for _, want := range []string{"SUBSCRIBED CONTACTS", "Engaged Acme customers", "340", "310"} {
		if !strings.Contains(output, want) {
			t.Errorf("expected output to contain %q, got:\n%s", want, output)
		}
	}
}

func TestContactSegmentsGetText(t *testing.T) {
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":`+segmentWithStats+`}`)
	})
	defer cleanup()

	viper.Set("output", "text")

	run(t, f, buf, "get", "--id", "12")

	output := buf.String()
	for _, want := range []string{"CONTACTS: 340\n", "SUBSCRIBED CONTACTS: 310\n"} {
		if !strings.Contains(output, want) {
			t.Errorf("expected output to contain %q, got:\n%s", want, output)
		}
	}
}

func TestContactSegmentsGetJSONKeepsSegmentAsIs(t *testing.T) {
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":`+segmentWithStats+`}`)
	})
	defer cleanup()

	viper.Set("output", "json")

	run(t, f, buf, "get", "--id", "12")

	assertJSONEqual(t, buf.String(), segmentWithStats)
}

func TestContactSegmentsCreate(t *testing.T) {
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/api/accounts/123/contacts/segments" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		// Flat body, conditions passed through as given.
		assertJSONEqual(t, readBody(t, r), `{"name":"Engaged Acme customers","conditions":`+conditions+`}`)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"data":`+segment+`}`)
	})
	defer cleanup()

	run(t, f, buf, "create", "--name", "Engaged Acme customers", "--conditions", conditions)

	output := buf.String()
	for _, want := range []string{"12", "Engaged Acme customers", `"value":"acme"`} {
		if !strings.Contains(output, want) {
			t.Errorf("expected output to contain %q, got:\n%s", want, output)
		}
	}
}

func TestContactSegmentsCreateWithoutConditions(t *testing.T) {
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		if got := readBody(t, r); got != `{"name":"Spring sale audience"}` {
			t.Errorf("expected a body without conditions, got %s", got)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"data":{"id":13,"name":"Spring sale audience","conditions":[],"created_at":"2026-11-21T09:40:05.789Z","updated_at":"2026-11-21T09:40:05.789Z"}}`)
	})
	defer cleanup()

	run(t, f, buf, "create", "--name", "Spring sale audience")
}

func TestContactSegmentsCreateFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "conditions.json")
	if err := os.WriteFile(path, []byte(conditions+"\n"), 0o600); err != nil {
		t.Fatalf("write conditions file: %v", err)
	}

	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		assertJSONEqual(t, readBody(t, r), `{"name":"Engaged Acme customers","conditions":`+conditions+`}`)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"data":`+segment+`}`)
	})
	defer cleanup()

	run(t, f, buf, "create", "--name", "Engaged Acme customers", "--conditions-file", path)
}

func TestContactSegmentsCreateMissingName(t *testing.T) {
	expectError(t, []string{"create", "--conditions", "[]"}, "--name is required")
}

func TestContactSegmentsInvalidConditions(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"not an array", []string{"create", "--name", "x", "--conditions", `{"name":"email"}`}, "invalid --conditions: must be a JSON array"},
		{"null", []string{"update", "--id", "12", "--conditions", "null"}, "invalid --conditions: must be a JSON array"},
		{"malformed", []string{"create", "--name", "x", "--conditions", `[[{"name":}]]`}, "invalid --conditions JSON"},
		{"missing file", []string{"create", "--name", "x", "--conditions-file", filepath.Join(t.TempDir(), "missing.json")}, "read file"},
		{"both flags", []string{"update", "--id", "12", "--conditions", "[]", "--conditions-file", "conditions.json"}, "[conditions conditions-file] were all set"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expectError(t, tc.args, tc.want)
		})
	}
}

func TestContactSegmentsUpdateNameOnly(t *testing.T) {
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Errorf("expected PATCH, got %s", r.Method)
		}
		if r.URL.Path != "/api/accounts/123/contacts/segments/12" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		// Conditions left out stay as they are; null would get a 422.
		if got := readBody(t, r); got != `{"name":"Acme customers"}` {
			t.Errorf("expected a body without conditions, got %s", got)
		}

		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":`+strings.Replace(segment, "Engaged Acme customers", "Acme customers", 1)+`}`)
	})
	defer cleanup()

	run(t, f, buf, "update", "--id", "12", "--name", "Acme customers")

	if !strings.Contains(buf.String(), "Acme customers") {
		t.Errorf("expected output to contain 'Acme customers', got:\n%s", buf.String())
	}
}

func TestContactSegmentsUpdateEmptyConditions(t *testing.T) {
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		if got := readBody(t, r); got != `{"conditions":[]}` {
			t.Errorf(`expected {"conditions":[]}, got %s`, got)
		}

		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":{"id":12,"name":"Engaged Acme customers","conditions":[],"created_at":"2026-11-20T10:15:30.123Z","updated_at":"2026-11-22T14:05:47.302Z"}}`)
	})
	defer cleanup()

	run(t, f, buf, "update", "--id", "12", "--conditions", "[]")
}

func TestContactSegmentsUpdateConditions(t *testing.T) {
	replacement := `[[{"name":"list_ids","operator":"equal","value":[3229]}]]`

	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		if got := readBody(t, r); got != `{"conditions":`+replacement+`}` {
			t.Errorf("expected only the new conditions, got %s", got)
		}

		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":{"id":12,"name":"Engaged Acme customers","conditions":`+replacement+`,"created_at":"2026-11-20T10:15:30.123Z","updated_at":"2026-11-22T14:05:47.302Z"}}`)
	})
	defer cleanup()

	run(t, f, buf, "update", "--id", "12", "--conditions", replacement)
}

func TestContactSegmentsUpdateNothingToUpdate(t *testing.T) {
	expectError(t, []string{"update", "--id", "12"}, "at least one of --name, --conditions or --conditions-file is required")
}

func TestContactSegmentsUpdateMissingID(t *testing.T) {
	expectError(t, []string{"update", "--name", "x"}, "--id is required")
}

func TestContactSegmentsInvalidSegmentError(t *testing.T) {
	f, _, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		io.WriteString(w, `{"errors":{"name":["has already been taken"],"conditions":["group 1, condition 2: operator is not valid for email"]}}`)
	})
	defer cleanup()

	cmd := contact_segments.NewCmdContactSegments(f)
	cmd.SetArgs([]string{"create", "--name", "Acme", "--conditions", `[[{"name":"email","operator":"after","value":"x"}]]`})
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	err := cmd.Execute()
	want := "API error 422: conditions group 1, condition 2: operator is not valid for email; name has already been taken"
	if err == nil || err.Error() != want {
		t.Fatalf("expected %q, got: %v", want, err)
	}
}

func TestContactSegmentsGetMissingID(t *testing.T) {
	expectError(t, []string{"get"}, "--id is required")
}

func TestContactSegmentsDelete(t *testing.T) {
	f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/api/accounts/123/contacts/segments/12" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusNoContent)
	})
	defer cleanup()

	run(t, f, buf, "delete", "--id", "12")

	if !strings.Contains(buf.String(), "Contact segment deleted successfully.") {
		t.Errorf("expected a success message, got:\n%s", buf.String())
	}
}

func TestContactSegmentsDeleteMissingID(t *testing.T) {
	expectError(t, []string{"delete"}, "--id is required")
}

// An Integer custom field takes values above 2^53, which a float64 rounds.
const largeIntegerSegment = `{"id":12,"name":"High scores","conditions":` +
	`[[{"name":"fields.score","operator":"greater_than","value":9007199254740993}]],` +
	`"created_at":"2026-11-20T10:15:30.123Z","updated_at":"2026-11-21T08:02:11.456Z",` +
	`"stats":{"contacts_count":340,"subscribed_contacts_count":310}}`

func TestContactSegmentsKeepLargeIntegersInConditions(t *testing.T) {
	commands := []struct {
		args []string
		body string
	}{
		{[]string{"list"}, `{"data":[` + largeIntegerSegment + `],"pagination":{"next_token":null}}`},
		{[]string{"get", "--id", "12"}, `{"data":` + largeIntegerSegment + `}`},
	}
	for _, format := range []string{"table", "text"} {
		for _, command := range commands {
			body := command.body
			t.Run(command.args[0]+" "+format, func(t *testing.T) {
				f, buf, cleanup := setupTest(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					io.WriteString(w, body)
				})
				defer cleanup()

				viper.Set("output", format)

				run(t, f, buf, command.args...)

				if !strings.Contains(buf.String(), `"value":9007199254740993`) {
					t.Errorf("expected the condition value as the API returned it, got:\n%s", buf.String())
				}
			})
		}
	}
}
