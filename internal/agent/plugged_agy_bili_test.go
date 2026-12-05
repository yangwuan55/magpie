package agent

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/gateway"
)

func throughOf(t *testing.T, a *Agent, prefix string) error {
	t.Helper()
	if a.through == nil {
		t.Fatal("agy has no through")
	}
	return a.through(prefix)
}

// The agent-agy plugin's agy carries billion-context's prefix as the
// built-in's does (AgyThrough): there is no file of agy's to put the
// address in, so the prefix rides the launch — the row's command and
// `magpie agy run` — and is kept in magpie's config folder. Off, both are
// on the gateway again and the record is gone.
func TestAgyPluginThroughBili(t *testing.T) {
	home, _, _, _ := agyPluginHome(t, "")
	moveAgy(t, home)
	t.Setenv("AGY_LLM_GATEWAY_URL", "")
	was := antigravityAdminPath
	antigravityAdminPath = func() string { return "" }
	t.Cleanup(func() { antigravityAdminPath = was })

	a, err := Find("agy")
	if err != nil {
		t.Fatal(err)
	}
	if a.Plugin == "" {
		t.Skip("agy isn't the plugin's here")
	}
	if err := a.Field("model").Set("magpie/deepseek/pro"); err != nil {
		t.Fatal(err)
	}
	const prefix = "http://127.0.0.1:8787/bili/"
	gw := gateway.URL()
	if s := a.Start(); !slices.Contains(s.Env, "GOOGLE_GEMINI_BASE_URL="+gw) {
		t.Fatalf("start off the lane: %+v", s.Env)
	}

	if err := throughOf(t, a, prefix); err != nil {
		t.Fatal(err)
	}
	mark := filepath.Join(appdir.Config(), "agy-through.json")
	if b, err := os.ReadFile(mark); err != nil || !strings.Contains(string(b), prefix) {
		t.Fatalf("mark %v: %s", err, b)
	}
	if u := AgyURL(a); u != prefix+gw {
		t.Fatalf("AgyURL %q", u)
	}
	if l := a.Launch(); !strings.Contains(l, prefix+gw) || strings.Count(l, "/bili/") != 1 {
		t.Fatalf("launch %q", l)
	}
	if s := a.Start(); !slices.Contains(s.Env, "GOOGLE_GEMINI_BASE_URL="+prefix+gw) {
		t.Fatalf("start on the lane: %+v", s.Env)
	}

	if err := throughOf(t, a, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(mark); !os.IsNotExist(err) {
		t.Fatalf("mark still there: %v", err)
	}
	if u := AgyURL(a); u != gw {
		t.Fatalf("AgyURL off the lane %q", u)
	}
	if l := a.Launch(); strings.Contains(l, "/bili/") {
		t.Fatalf("launch off the lane %q", l)
	}

	// agy must be on magpie first: switching the lane on without a pick of
	// magpie's is refused
	if err := a.Field("model").Set("gemini-3-pro"); err != nil {
		t.Fatal(err)
	}
	if err := throughOf(t, a, prefix); err == nil {
		t.Fatal("the lane went on without agy on magpie")
	}
	if _, err := os.Stat(mark); !os.IsNotExist(err) {
		t.Fatalf("mark written without a pick: %v", err)
	}
}
