package git

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/lunarway/shuttle/pkg/errors"
	"github.com/lunarway/shuttle/pkg/ui"
	"github.com/stretchr/testify/require"
)

func TestGetGitPlanWithMergeConflict(t *testing.T) {
	root := t.TempDir()
	plan := filepath.Join(root, "plan")
	require.NoError(t, os.Mkdir(plan, 0o755))
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = plan
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", output)
	}
	runGit("init", "--initial-branch=main")
	runGit("config", "user.name", "Shuttle Test")
	runGit("config", "user.email", "test@example.com")
	runGit("commit", "--allow-empty", "-m", "initial")
	runGit("checkout", "-b", "other")
	file := filepath.Join(plan, "conflicted file.txt")
	require.NoError(t, os.WriteFile(file, []byte("other\n"), 0o644))
	runGit("add", ".")
	runGit("commit", "-m", "other")
	runGit("checkout", "main")
	require.NoError(t, os.WriteFile(file, []byte("main\n"), 0o644))
	runGit("add", ".")
	runGit("commit", "-m", "main")
	merge := exec.Command("git", "merge", "other")
	merge.Dir = plan
	output, err := merge.CombinedOutput()
	require.Error(t, err, "%s", output)
	require.Contains(t, string(output), "CONFLICT")
	t.Setenv("SHUTTLE_PLANS_ALREADY_VALIDATED", "")

	_, err = GetGitPlan("https://github.com/lunarway/test-plan.git", root,
		ui.Create(io.Discard, io.Discard), false, "")
	var exitCode *errors.ExitCode
	require.ErrorAs(t, err, &exitCode)
	require.Equal(t, 9, exitCode.Code)
	require.Contains(t, exitCode.Message, "Please resolve merge conflicts")
}
