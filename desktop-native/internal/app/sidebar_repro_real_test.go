package app

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/yetone/alma/desktop-native/internal/api"
)

// Reproduces the real data seen on this machine (2026-12-27): a project, its
// auto worktree (3 threads: the review main + two herdr dispatch follow-ups),
// and the current Default chat. sbProjBuild must file the review thread under
// the project group.
func TestSidebarRealDataRepro(t *testing.T) {
	a := New()
	a.settingsTree = map[string]any{}
	at := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	proj, wt, def := "ws-proj", "ws-wt", "ws-def"
	a.sb.workspaces = []api.Workspace{
		{ID: def, Name: "Default", Path: "/default", CreatedAt: at, UpdatedAt: at},
		{ID: proj, Name: "system-backend", Path: "/repo", CreatedAt: at, UpdatedAt: at},
		{ID: wt, Name: "system-backend (concerned-falcon)", Path: "/wt", IsWorktree: true,
			ParentWorkspaceID: &proj, CreatedAt: at, UpdatedAt: at},
	}
	reviewMeta := `{"useWorktree":true,"chronology":{},"readAt":1798302152364,"autoTitle":"使用codex对当前项目进行代码审查"}`
	herdrMeta := `{"personalRun":{"runId":"abc","kind":"dispatch","parentThreadId":"review"},"chronology":{},"readAt":1798304000000}`
	a.threads = []api.Thread{
		{ID: "review", Title: "使用codex对当前项目进行代码审查，不要改代码，注意先注册到herdr上",
			WorkspaceID: &wt, Metadata: jsonRaw(reviewMeta), UpdatedAt: at},
		{ID: "herdr1", Title: "herdr · concerned-falcon", WorkspaceID: &wt,
			Metadata: jsonRaw(herdrMeta), UpdatedAt: at},
		{ID: "herdr2", Title: "herdr · concerned-falcon", WorkspaceID: &wt,
			Metadata: jsonRaw(herdrMeta), UpdatedAt: at},
		{ID: "cur", Title: "审查会话消失排查", WorkspaceID: &def, UpdatedAt: at},
	}
	a.threadsReady = true
	a.sb.projKey = sbProjKey{}
	a.sb.proj.rev++
	a.sbProjBuild()
	for _, g := range a.sb.proj.groups {
		t.Logf("GROUP %s name=%q threads=%d", g.id, g.name, len(g.threads))
		for _, ti := range g.threads {
			if th := a.sbThread(ti); th != nil {
				t.Logf("   - %s | %s", th.ID, th.Title)
			}
		}
	}
	found := false
	for _, g := range a.sb.proj.groups {
		if g.id != proj {
			continue
		}
		for _, ti := range g.threads {
			if th := a.sbThread(ti); th != nil && th.ID == "review" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("review thread NOT under project group %s", proj)
	}
}

func jsonRaw(s string) json.RawMessage {
	return json.RawMessage(s)
}

// The personal agent's main conversation, when it is filed under a real
// project (a worktree's root included), stays a row in that project's group:
// the sidebar card stands in for it only in the default workspace.
func TestSidebarPersonalMainUnderProjectStaysListed(t *testing.T) {
	a := New()
	a.settingsTree = map[string]any{}
	at := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	proj, wt, def := "ws-proj", "ws-wt", "ws-def"
	a.sb.workspaces = []api.Workspace{
		{ID: def, Name: "Default", Path: "/default", IsDefault: true, CreatedAt: at, UpdatedAt: at},
		{ID: proj, Name: "system-backend", Path: "/repo", CreatedAt: at, UpdatedAt: at},
		{ID: wt, Name: "system-backend (concerned-falcon)", Path: "/wt", IsWorktree: true,
			ParentWorkspaceID: &proj, CreatedAt: at, UpdatedAt: at},
	}
	a.threads = []api.Thread{
		{ID: "review", Title: "使用codex对当前项目进行代码审查", WorkspaceID: &wt, UpdatedAt: at},
	}
	// The personal agent claimed this chat as its main conversation.
	a.sb.pers.id = "review"
	a.threadsReady = true
	a.sb.projKey = sbProjKey{}
	a.sb.proj.rev++
	a.sbProjBuild()
	found := false
	for _, g := range a.sb.proj.groups {
		for _, ti := range g.threads {
			if th := a.sbThread(ti); th != nil && th.ID == "review" && g.id == proj {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("personal main conversation under project must stay listed in the project group")
	}
}
