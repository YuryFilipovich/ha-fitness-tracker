package main

import (
	"archive/tar"
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/store"
)

// TestBackupAndRestore follows a cold Home Assistant backup with the real program:
// stop it, archive the data folder, lose the folder, unpack the archive, start again.
func TestBackupAndRestore(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "app")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	data := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(data, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(data, "fitness.db")
	today, err := time.Parse(time.DateOnly, day.Of(time.Now()))
	if err != nil {
		t.Fatal(err)
	}
	slugs := []string{"push-ups", "crunches", "plank", "side-plank", "dead-bugs", "bulgarian-split-squats", "squats", "wall-sit"}
	path := func(person, daysAgo int) string {
		return fmt.Sprintf("api/people/%d/exercise-days/%s", person, today.AddDate(0, 0, -daysAgo).Format(time.DateOnly))
	}

	app := start(t, bin, file)
	for _, name := range []string{"Anna", "Ben"} {
		app.call("POST", "api/people", fmt.Sprintf(`{"name":%q,"colour":"#ff7a1a","step_goal":1000000}`, name))
	}
	for person := 1; person <= 2; person++ {
		for ago := 0; ago < 30; ago++ {
			for i, slug := range slugs {
				log := fmt.Sprintf(`{"sets":[%d,%d,%d],"total":null}`, 10+ago, 10+i, 10+person)
				if (ago+i)%4 == 0 {
					log = fmt.Sprintf(`{"sets":[],"total":%d}`, 30+ago+i+person)
				}
				app.call("PUT", path(person, ago)+"/"+slug, `{"expected":{"sets":[],"total":null},"log":`+log+`}`)
			}
		}
	}
	screens := func() string {
		var all strings.Builder
		all.WriteString(app.call("GET", "api/people", ""))
		for person := 1; person <= 2; person++ {
			for ago := 0; ago < 30; ago++ {
				all.WriteString(app.call("GET", path(person, ago), ""))
			}
		}
		return all.String()
	}
	screensBefore := screens()
	app.stop()
	rowsBefore := dump(t, file)
	if n := strings.Count(rowsBefore, "\nexercise_entries|"); n != 1200 {
		t.Fatalf("%d entries before the backup, want 1200", n)
	}
	backup := pack(t, data)

	// Something is logged after the backup, then the drive is lost.
	app = start(t, bin, file)
	app.call("PUT", path(1, 40)+"/squats", `{"expected":{"sets":[],"total":null},"log":{"sets":[99],"total":null}}`)
	app.stop()
	if dump(t, file) == rowsBefore {
		t.Fatal("the comparison does not notice a new entry")
	}
	if err := os.RemoveAll(data); err != nil {
		t.Fatal(err)
	}

	unpack(t, backup, data)
	if dump(t, file) != rowsBefore {
		t.Fatal("the restored rows differ from the original")
	}
	app = start(t, bin, file)
	if screens() != screensBefore {
		t.Fatal("the restored app shows something else than the original")
	}
	app.call("PUT", path(1, 40)+"/squats", `{"expected":{"sets":[],"total":null},"log":{"sets":[20],"total":null}}`)
	app.stop()
}

// TestPowerCut ends the real program without a warning, in the middle of saving. What the
// page was told is saved has to be there afterwards, and the app has to start again.
func TestPowerCut(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "app")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	file := filepath.Join(t.TempDir(), "fitness.db")
	app := start(t, bin, file)
	app.call("POST", "api/people", `{"name":"Anna","colour":"#ff7a1a"}`)
	date := day.Of(time.Now())
	for round := range 5 {
		var saved atomic.Int64
		done := make(chan struct{})
		go func() {
			defer close(done)
			for i := 1; ; i++ {
				body := fmt.Sprintf(`{"key":"%d-%d","date":%q,"distance_m":1000,"seconds":360}`, round, i, date)
				res, err := http.Post(app.base+"api/people/1/runs", "application/json", strings.NewReader(body))
				if err != nil {
					return
				}
				res.Body.Close()
				if res.StatusCode == http.StatusNoContent {
					saved.Store(int64(i))
				}
			}
		}()
		for saved.Load() < 20 {
			time.Sleep(time.Millisecond)
		}
		app.cmd.Process.Kill()
		app.cmd.Wait()
		<-done
		rows := dump(t, file) // also checks the file
		for i := range saved.Load() {
			if !strings.Contains(rows, fmt.Sprintf(`"%d-%d"`, round, i+1)) {
				t.Errorf("round %d: run %d of %d is gone", round, i+1, saved.Load())
			}
		}
		app = start(t, bin, file)
	}
	app.stop()
}

type process struct {
	t    *testing.T
	cmd  *exec.Cmd
	base string
}

func start(t *testing.T, bin, file string) *process {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), "FITNESS_ALLOWED_ADDR=127.0.0.1", "FITNESS_LISTEN="+addr, "FITNESS_DB="+file)
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill() })
	r := &process{t, cmd, "http://" + addr + "/"}
	for range 100 {
		if res, err := http.Get(r.base + "api/people"); err == nil {
			res.Body.Close()
			return r
		}
		time.Sleep(50 * time.Millisecond)
	}
	cmd.Process.Kill()
	cmd.Wait()
	t.Fatalf("the app did not start:\n%s", output.String())
	return nil
}

func (r *process) call(method, path, body string) string {
	r.t.Helper()
	req, err := http.NewRequest(method, r.base+path, strings.NewReader(body))
	if err != nil {
		r.t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer res.Body.Close()
	got, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode >= 300 {
		r.t.Fatalf("%s %s: %d %s %v", method, path, res.StatusCode, got, err)
	}
	return string(got)
}

// stop ends the app the way Home Assistant does.
func (r *process) stop() {
	r.t.Helper()
	if err := r.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		r.t.Fatal(err)
	}
	if err := r.cmd.Wait(); err != nil {
		r.t.Fatalf("the app did not stop cleanly: %v", err)
	}
}

// dump checks the file and returns every row of every table as text.
func dump(t *testing.T, file string) string {
	t.Helper()
	db, err := store.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var check string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&check); err != nil || check != "ok" {
		t.Fatalf("integrity check: %s %v", check, err)
	}
	var out strings.Builder
	for _, table := range column(t, db, `SELECT name FROM sqlite_schema WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`) {
		rows, err := db.Query(`SELECT * FROM ` + table + ` ORDER BY rowid`)
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			values, targets := make([]any, len(cols)), make([]any, len(cols))
			for i := range values {
				targets[i] = &values[i]
			}
			if err := rows.Scan(targets...); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&out, "\n%s|%#v", table, values)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		rows.Close()
	}
	return out.String()
}

func column(t *testing.T, db *sql.DB, query string) []string {
	t.Helper()
	rows, err := db.Query(query)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var all []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		all = append(all, s)
	}
	return all
}

func pack(t *testing.T, dir string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	if err := w.AddFS(os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func unpack(t *testing.T, archive []byte, dir string) {
	t.Helper()
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	r := tar.NewReader(bytes.NewReader(archive))
	for {
		h, err := r.Next()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		body, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(h.Name)), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
