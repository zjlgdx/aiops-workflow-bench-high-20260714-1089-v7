package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAddPersistsTrimmedTodosForLaterListProcesses(t *testing.T) {
	binary := buildCLI(t)
	database := filepath.Join(t.TempDir(), "todos.json")

	stdout, stderr, err := runCLI(t, binary, database, "add", "  Buy milk  ")
	assertCommandResult(t, stdout, stderr, err, "added 1\n", "", true)

	stdout, stderr, err = runCLI(t, binary, database, "add", "Walk dog")
	assertCommandResult(t, stdout, stderr, err, "added 2\n", "", true)

	stdout, stderr, err = runCLI(t, binary, database, "list")
	assertCommandResult(t, stdout, stderr, err, "1\tactive\tBuy milk\n2\tactive\tWalk dog\n", "", true)
}

func TestAddRejectsEmptyTitleWithoutModifyingDatabase(t *testing.T) {
	binary := buildCLI(t)
	database := filepath.Join(t.TempDir(), "todos.json")

	stdout, stderr, err := runCLI(t, binary, database, "add", "Keep me")
	assertCommandResult(t, stdout, stderr, err, "added 1\n", "", true)
	wantDatabase, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database before invalid add: %v", err)
	}

	stdout, stderr, err = runCLI(t, binary, database, "add", " \t\n ")
	assertCommandResult(t, stdout, stderr, err, "", "title must not be empty\n", false)

	gotDatabase, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database after invalid add: %v", err)
	}
	if !bytes.Equal(gotDatabase, wantDatabase) {
		t.Fatalf("database changed after invalid add:\nwant %q\n got %q", wantDatabase, gotDatabase)
	}
}

func TestAddRejectsTitlesWithOutputDelimitersWithoutModifyingDatabase(t *testing.T) {
	binary := buildCLI(t)
	database := filepath.Join(t.TempDir(), "todos.json")

	stdout, stderr, err := runCLI(t, binary, database, "add", "Keep me")
	assertCommandResult(t, stdout, stderr, err, "added 1\n", "", true)
	wantDatabase, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database before invalid adds: %v", err)
	}

	for _, title := range []string{"two\nlines", "two\tfields"} {
		stdout, stderr, err = runCLI(t, binary, database, "add", title)
		assertCommandResult(t, stdout, stderr, err, "", "title must not contain tabs or newlines\n", false)

		gotDatabase, err := os.ReadFile(database)
		if err != nil {
			t.Fatalf("read database after invalid add: %v", err)
		}
		if !bytes.Equal(gotDatabase, wantDatabase) {
			t.Fatalf("database changed after invalid add %q:\nwant %q\n got %q", title, wantDatabase, gotDatabase)
		}
	}
}

func TestListPrintsPersistedTodosInIDOrder(t *testing.T) {
	binary := buildCLI(t)
	database := filepath.Join(t.TempDir(), "todos.json")
	if err := os.WriteFile(database, []byte(`[{"id":2,"status":"active","title":"Second"},{"id":1,"status":"active","title":"First"}]`), 0o600); err != nil {
		t.Fatalf("write out-of-order database: %v", err)
	}

	stdout, stderr, err := runCLI(t, binary, database, "list")
	assertCommandResult(t, stdout, stderr, err, "1\tactive\tFirst\n2\tactive\tSecond\n", "", true)
}

func TestAddTreatsExistingEmptyDatabaseAsNew(t *testing.T) {
	binary := buildCLI(t)
	database := filepath.Join(t.TempDir(), "todos.json")
	if err := os.WriteFile(database, nil, 0o600); err != nil {
		t.Fatalf("create empty database: %v", err)
	}

	stdout, stderr, err := runCLI(t, binary, database, "add", "Buy milk")
	assertCommandResult(t, stdout, stderr, err, "added 1\n", "", true)

	stdout, stderr, err = runCLI(t, binary, database, "list")
	assertCommandResult(t, stdout, stderr, err, "1\tactive\tBuy milk\n", "", true)
}

func buildCLI(t *testing.T) string {
	t.Helper()
	name := "todo"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", binary, ".")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}
	return binary
}

func runCLI(t *testing.T, binary, database string, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Env = append(os.Environ(), "TODO_DB="+database)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func assertCommandResult(t *testing.T, stdout, stderr string, err error, wantStdout, wantStderr string, wantSuccess bool) {
	t.Helper()
	if wantSuccess && err != nil {
		t.Fatalf("command failed: %v\nstdout: %q\nstderr: %q", err, stdout, stderr)
	}
	if !wantSuccess && err == nil {
		t.Fatalf("command unexpectedly succeeded\nstdout: %q\nstderr: %q", stdout, stderr)
	}
	if stdout != wantStdout {
		t.Errorf("stdout = %q, want %q", stdout, wantStdout)
	}
	if stderr != wantStderr {
		t.Errorf("stderr = %q, want %q", stderr, wantStderr)
	}
}
