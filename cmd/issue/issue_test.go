package issue

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

var fakeResponses = map[string]string{
	"GET /api/v2/projects/PRJ":            `{"id":7,"projectKey":"PRJ","name":"p"}`,
	"GET /api/v2/projects/PRJ/issueTypes": `[{"id":3,"name":"バグ"}]`,
	"GET /api/v2/projects/PRJ/categories": `[{"id":4,"name":"画面"},{"id":8,"name":"仕様"}]`,
	"GET /api/v2/priorities":              `[{"id":2,"name":"高"}]`,
	"GET /api/v2/resolutions":             `[{"id":0,"name":"対応済み"},{"id":1,"name":"対応しない"}]`,
	"POST /api/v2/space/attachment":       `{"id":55,"name":"a.txt","size":3}`,
	"GET /api/v2/issues/PRJ-1":            `{"id":10,"projectId":7,"issueKey":"PRJ-1","summary":"件名"}`,
	"PATCH /api/v2/issues/PRJ-1":          `{"id":10,"projectId":7,"issueKey":"PRJ-1","summary":"件名"}`,
	"POST /api/v2/issues":                 `{"id":11,"projectId":7,"issueKey":"PRJ-2","summary":"件名"}`,
	"GET /api/v2/projects/PRJ/users":      `[{"id":6,"name":"山田 太郎"},{"id":9,"name":"鈴木"}]`,
	"POST /api/v2/issues/PRJ-1/comments":  `{"id":20,"content":"c"}`,
}

// fakeBacklog serves fakeResponses from a config in a temporary HOME and
// returns the form of each request, keyed by "METHOD path".
func fakeBacklog(t *testing.T) map[string]url.Values {
	t.Helper()
	seen := map[string]url.Values{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		key := r.Method + " " + r.URL.Path
		seen[key] = r.PostForm
		body, ok := fakeResponses[key]
		if !ok {
			t.Errorf("unexpected request %s", key)
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)

	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".config", "bl")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := fmt.Sprintf("current_space: t\nspaces:\n  t:\n    space_url: %s\n    api_key: KEY\n    default_project: PRJ\n", srv.URL)
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	return seen
}

func run(cmd *cobra.Command, args ...string) error {
	cmd.SetArgs(args)
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SilenceUsage = true
	return cmd.Execute()
}

func writeFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "body.md")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestEditDescriptionAndCategory(t *testing.T) {
	seen := fakeBacklog(t)
	if err := run(newEditCmd(), "PRJ-1", "-d", "新しい本文", "--category", "画面", "--category", "仕様"); err != nil {
		t.Fatal(err)
	}
	got := seen["PATCH /api/v2/issues/PRJ-1"]
	if got.Get("description") != "新しい本文" {
		t.Errorf("description = %q", got.Get("description"))
	}
	if ids := strings.Join(got["categoryId[]"], ","); ids != "4,8" {
		t.Errorf("categoryId[] = %q, want 4,8", ids)
	}
}

func TestEditDescriptionFromFile(t *testing.T) {
	seen := fakeBacklog(t)
	body := "## 概要\n\n複数行の\n本文\n"
	if err := run(newEditCmd(), "PRJ-1", "--description-file", writeFile(t, body)); err != nil {
		t.Fatal(err)
	}
	if got := seen["PATCH /api/v2/issues/PRJ-1"].Get("description"); got != body {
		t.Errorf("description = %q, want %q", got, body)
	}
}

func TestEditEmptyDescriptionClears(t *testing.T) {
	seen := fakeBacklog(t)
	if err := run(newEditCmd(), "PRJ-1", "-d", ""); err != nil {
		t.Fatal(err)
	}
	got := seen["PATCH /api/v2/issues/PRJ-1"]
	if !got.Has("description") || got.Get("description") != "" {
		t.Errorf("-d \"\" must send an empty description: %v", got)
	}
}

func TestEditWithoutDescriptionKeepsIt(t *testing.T) {
	seen := fakeBacklog(t)
	if err := run(newEditCmd(), "PRJ-1", "--comment", "更新"); err != nil {
		t.Fatal(err)
	}
	got := seen["PATCH /api/v2/issues/PRJ-1"]
	if got.Has("description") || got.Has("categoryId[]") {
		t.Errorf("unset flags must not be sent: %v", got)
	}
}

func TestEditRejectsBadInput(t *testing.T) {
	cases := map[string][]string{
		"unknown category": {"PRJ-1", "--category", "無い"},
		"both body flags":  {"PRJ-1", "-d", "a", "--description-file", "x"},
		"missing file":     {"PRJ-1", "--description-file", "/nonexistent/body.md"},
		"empty file path":  {"PRJ-1", "--description-file", ""},
		"empty summary":    {"PRJ-1", "--summary", ""},
		"unknown type":     {"PRJ-1", "--type", "無い"},
		"unknown reason":   {"PRJ-1", "--resolution", "無い"},
		"bad hours":        {"PRJ-1", "--actual-hours", "2h"},
		"negative hours":   {"PRJ-1", "--estimated-hours", "-1"},
		"NaN hours":        {"PRJ-1", "--estimated-hours", "NaN"},
		"missing attach":   {"PRJ-1", "--attach", "/nonexistent/a.txt"},
	}
	for name, args := range cases {
		seen := fakeBacklog(t)
		if err := run(newEditCmd(), args...); err == nil {
			t.Errorf("%s: expected error", name)
		}
		if _, ok := seen["PATCH /api/v2/issues/PRJ-1"]; ok {
			t.Errorf("%s: issue must not be updated", name)
		}
	}
}

func TestCreateDescriptionFileAndCategory(t *testing.T) {
	seen := fakeBacklog(t)
	body := "長い\n本文\n"
	err := run(newCreateCmd(), "-s", "件名", "-t", "バグ", "--priority", "高",
		"--description-file", writeFile(t, body), "--category", "仕様", "--category", "画面")
	if err != nil {
		t.Fatal(err)
	}
	got := seen["POST /api/v2/issues"]
	if got.Get("description") != body {
		t.Errorf("description = %q, want %q", got.Get("description"), body)
	}
	if ids := strings.Join(got["categoryId[]"], ","); ids != "8,4" {
		t.Errorf("categoryId[] = %q, want 8,4", ids)
	}

	seen = fakeBacklog(t)
	if err := run(newCreateCmd(), "-s", "件名", "-t", "バグ", "--priority", "高", "--category", "無い"); err == nil {
		t.Error("unknown category: expected error")
	}
	if _, ok := seen["POST /api/v2/issues"]; ok {
		t.Error("unknown category: issue must not be created")
	}
}

func TestCommentMention(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"--mention", "山田 太郎", "-b", "本文"}, "<@U6> さま\n\n本文"},
		{[]string{"--mention", "山田 太郎", "--mention", "鈴木", "--honorific", "様", "-b", "本文"}, "<@U6> <@U9> 様\n\n本文"},
		{[]string{"--mention", "鈴木", "--honorific", "", "-b", "本文"}, "<@U9>\n\n本文"},
		{[]string{"-b", "本文"}, "本文"},
	}
	for _, c := range cases {
		seen := fakeBacklog(t)
		if err := run(newCommentCmd(), append([]string{"PRJ-1"}, c.args...)...); err != nil {
			t.Fatalf("%v: %v", c.args, err)
		}
		if got := seen["POST /api/v2/issues/PRJ-1/comments"].Get("content"); got != c.want {
			t.Errorf("%v: content = %q, want %q", c.args, got, c.want)
		}
	}

	seen := fakeBacklog(t)
	if err := run(newCommentCmd(), "PRJ-1", "--mention", "無い", "-b", "本文"); err == nil {
		t.Error("unknown user: expected error")
	}
	if _, ok := seen["POST /api/v2/issues/PRJ-1/comments"]; ok {
		t.Error("unknown user: comment must not be added")
	}
}

func TestEditCommentMention(t *testing.T) {
	seen := fakeBacklog(t)
	if err := run(newEditCmd(), "PRJ-1", "--comment", "更新しました", "--mention", "鈴木"); err != nil {
		t.Fatal(err)
	}
	if got := seen["PATCH /api/v2/issues/PRJ-1"].Get("comment"); got != "<@U9> さま\n\n更新しました" {
		t.Errorf("comment = %q", got)
	}

	seen = fakeBacklog(t)
	if err := run(newEditCmd(), "PRJ-1", "--mention", "鈴木"); err == nil {
		t.Error("--mention without --comment: expected error")
	}
	if _, ok := seen["PATCH /api/v2/issues/PRJ-1"]; ok {
		t.Error("--mention without --comment: issue must not be updated")
	}
}

func TestEditSummaryTypeHoursResolutionAttach(t *testing.T) {
	seen := fakeBacklog(t)
	err := run(newEditCmd(), "PRJ-1", "--summary", "新しい件名", "--type", "バグ",
		"--estimated-hours", "2.50", "--actual-hours", "3", "--resolution", "対応済み",
		"--attach", writeFile(t, "abc"))
	if err != nil {
		t.Fatal(err)
	}
	got := seen["PATCH /api/v2/issues/PRJ-1"]
	// resolutionId 0 is a real value ("対応済み"), not "unset".
	for key, want := range map[string]string{
		"summary": "新しい件名", "issueTypeId": "3", "estimatedHours": "2.5",
		"actualHours": "3", "resolutionId": "0", "attachmentId[]": "55",
	} {
		if got.Get(key) != want {
			t.Errorf("%s = %q, want %q", key, got.Get(key), want)
		}
	}
}

func TestEditUploadsNothingOnBadInput(t *testing.T) {
	good := writeFile(t, "abc")
	for name, args := range map[string][]string{
		"bad hours":    {"--attach", good, "--actual-hours", "2h"},
		"two files":    {"--attach", good, "--attach", good},
		"missing file": {"--attach", "/nonexistent/a.txt"},
		"directory":    {"--attach", t.TempDir()},
	} {
		seen := fakeBacklog(t)
		if err := run(newEditCmd(), append([]string{"PRJ-1"}, args...)...); err == nil {
			t.Errorf("%s: expected error", name)
		}
		if _, ok := seen["POST /api/v2/space/attachment"]; ok {
			t.Errorf("%s: nothing must be uploaded", name)
		}
		if _, ok := seen["PATCH /api/v2/issues/PRJ-1"]; ok {
			t.Errorf("%s: issue must not be updated", name)
		}
	}
}

func TestEditEmptyHoursAndResolutionClear(t *testing.T) {
	seen := fakeBacklog(t)
	if err := run(newEditCmd(), "PRJ-1", "--estimated-hours", "", "--actual-hours", "", "--resolution", ""); err != nil {
		t.Fatal(err)
	}
	got := seen["PATCH /api/v2/issues/PRJ-1"]
	for _, key := range []string{"estimatedHours", "actualHours", "resolutionId"} {
		if !got.Has(key) || got.Get(key) != "" {
			t.Errorf("%s must be sent empty: %v", key, got)
		}
	}
}

func TestProjectKeyOf(t *testing.T) {
	for key, want := range map[string]string{"PRJ-1": "PRJ", "KKK_RENEW-2571": "KKK_RENEW", "12345": "12345"} {
		if got := projectKeyOf(key); got != want {
			t.Errorf("projectKeyOf(%q) = %q, want %q", key, got, want)
		}
	}
}
