package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Tests of .github/scripts/spec-sync-ready.sh, which the spec sync runs after a sync whose
// checks pass, and of how spec-sync.yml runs it. The real script runs under bash with a
// stand-in gh (this test binary, see TestMain) that replays testdata/spec_sync_ready_gh.json,
// synthetic responses shaped like GitHub's, and only logs `gh pr ready`. Nothing touches the
// network.

const readyFixture = "testdata/spec_sync_ready_gh.json"

type ghResponse struct {
	Stdout string            `json:"stdout"`
	Stderr string            `json:"stderr"`
	Exit   int               `json:"exit"`
	Pages  []json.RawMessage `json:"pages"`
}

type readyCase struct {
	Case     string      `json:"case"`
	View     ghResponse  `json:"view"`
	Timeline *ghResponse `json:"timeline"`
	Ready    *ghResponse `json:"ready"`
	Expect   string      `json:"expect"`
}

type readyFixtureFile struct {
	Repository   string               `json:"repository"`
	PullRequests map[string]readyCase `json:"pull_requests"`
}

func TestMain(m *testing.M) {
	if os.Getenv("SPEC_SYNC_GH_STUB") == "1" {
		os.Exit(ghStub(os.Args[1:]))
	}
	os.Exit(m.Run())
}

// ghStub answers only the exact commands the script runs; anything else exits 99.
func ghStub(args []string) int {
	var f readyFixtureFile
	data, err := os.ReadFile(os.Getenv("GH_FIXTURE"))
	if err == nil {
		err = json.Unmarshal(data, &f)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "stub:", err)
		return 98
	}
	reply := func(r ghResponse) int {
		fmt.Print(r.Stdout)
		fmt.Fprint(os.Stderr, r.Stderr)
		return r.Exit
	}
	repo := f.Repository
	for number, c := range f.PullRequests {
		switch {
		case reflect.DeepEqual(args, []string{"pr", "view", number, "--repo", repo, "--json", "isDraft,author",
			"--jq", `"\(.isDraft) \(.author.login)"`}):
			return reply(c.View)
		case c.Timeline != nil && reflect.DeepEqual(args, []string{"api", "--paginate",
			"repos/" + repo + "/issues/" + number + "/timeline?per_page=100"}):
			if c.Timeline.Pages != nil {
				for _, page := range c.Timeline.Pages {
					fmt.Println(string(page))
				}
				return 0
			}
			return reply(*c.Timeline)
		case reflect.DeepEqual(args, []string{"pr", "ready", number, "--repo", repo}):
			log, err := os.OpenFile(os.Getenv("GH_READY_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			if err != nil {
				return 97
			}
			fmt.Fprintln(log, strings.Join(args, " "))
			log.Close()
			if c.Ready != nil {
				return reply(*c.Ready)
			}
			return 0
		}
	}
	fmt.Fprintln(os.Stderr, "no recorded response for: gh "+strings.Join(args, " "))
	return 99
}

func loadReadyFixture(t *testing.T) readyFixtureFile {
	t.Helper()
	var f readyFixtureFile
	data, err := os.ReadFile(readyFixture)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestSpecSyncReadyScript(t *testing.T) {
	for _, tool := range []string{"bash", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("needs %s", tool)
		}
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := filepath.Abs(readyFixture)
	if err != nil {
		t.Fatal(err)
	}
	f := loadReadyFixture(t)
	for number, c := range f.PullRequests {
		t.Run(number+" "+c.Case, func(t *testing.T) {
			dir := t.TempDir()
			gh := filepath.Join(dir, "gh")
			stub := fmt.Sprintf("#!/bin/sh\nSPEC_SYNC_GH_STUB=1 exec %q \"$@\"\n", self)
			if err := os.WriteFile(gh, []byte(stub), 0o755); err != nil {
				t.Fatal(err)
			}
			log := filepath.Join(dir, "ready.log")
			cmd := exec.Command("bash", "../.github/scripts/spec-sync-ready.sh", number)
			cmd.Env = append(os.Environ(),
				"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"GITHUB_REPOSITORY="+f.Repository,
				"GH_FIXTURE="+fixture,
				"GH_READY_LOG="+log,
			)
			out, err := cmd.CombinedOutput()
			if strings.Contains(string(out), "no recorded response") {
				t.Fatalf("unexpected gh command:\n%s", out)
			}
			var calls []string
			if data, readErr := os.ReadFile(log); readErr == nil {
				calls = strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
			}
			readyCall := []string{"pr ready " + number + " --repo " + f.Repository}
			switch c.Expect {
			case "ready":
				if err != nil || !reflect.DeepEqual(calls, readyCall) {
					t.Fatalf("want marked ready; err=%v calls=%v\n%s", err, calls, out)
				}
			case "left":
				if err != nil || len(calls) != 0 {
					t.Fatalf("want left a draft; err=%v calls=%v\n%s", err, calls, out)
				}
			case "fail":
				if err == nil || len(calls) != 0 {
					t.Fatalf("want a failed step and no change; err=%v calls=%v\n%s", err, calls, out)
				}
			case "fail-after-ready":
				if err == nil || !reflect.DeepEqual(calls, readyCall) {
					t.Fatalf("want a failed ready call; err=%v calls=%v\n%s", err, calls, out)
				}
			default:
				t.Fatalf("unknown expectation %q", c.Expect)
			}
		})
	}
}

func TestSpecSyncReadyFixtureCoversEachDecision(t *testing.T) {
	got := map[string]string{}
	for _, c := range loadReadyFixture(t).PullRequests {
		got[c.Case] = c.Expect
	}
	for name, want := range map[string]string{
		"draft SPEC_SYNC_TOKEN opened, labelled by the workflow token":            "ready",
		"draft SPEC_SYNC_TOKEN opened, no workflow label":                         "left",
		"draft a maintainer opened and labelled spec-sync-created-draft":          "left",
		"labelled automation draft, a maintainer's conversion on the second page": "left",
		"the sync converted it, then a maintainer converted it again":             "left",
		"converted only by the sync's workflow token":                             "ready",
		"timeline lookup fails on a known draft":                                  "fail",
		"timeline lookup returns an empty object":                                 "fail",
	} {
		if got[name] != want {
			t.Errorf("%s: got %q, want %q", name, got[name], want)
		}
	}
}

// The workflow converts and labels with the workflow token, and clears a draft only through
// the script.
func TestSpecSyncWorkflowDraftWiring(t *testing.T) {
	data, err := os.ReadFile("../.github/workflows/spec-sync.yml")
	if err != nil {
		t.Fatal(err)
	}
	w := string(data)
	for _, want := range []string{
		"          ACTIONS_TOKEN: ${{ github.token }}\n",
		`              GH_TOKEN="$ACTIONS_TOKEN" gh pr ready "$number" --repo "$GITHUB_REPOSITORY" --undo` + "\n",
		`              GH_TOKEN="$ACTIONS_TOKEN" gh pr edit "${url##*/}" --repo "$GITHUB_REPOSITORY" \` + "\n" +
			"                --add-label spec-sync-created-draft\n",
		"          else\n" +
			"            # Clears only a draft the sync made, never a maintainer's.\n" +
			`            bash .github/scripts/spec-sync-ready.sh "$number"` + "\n" +
			"          fi\n",
		"      - name: Fail the run when a check failed\n" +
			"        if: steps.checks.outputs.failed == 'true'\n",
	} {
		if !strings.Contains(w, want) {
			t.Errorf("spec-sync.yml lacks:\n%s", want)
		}
	}
	// The only `gh pr ready` that clears a draft is the script's.
	for _, line := range strings.Split(w, "\n") {
		if strings.Contains(line, "gh pr ready") && !strings.Contains(line, "--undo") {
			t.Errorf("spec-sync.yml marks a pull request ready outside the script: %s", strings.TrimSpace(line))
		}
	}
}
