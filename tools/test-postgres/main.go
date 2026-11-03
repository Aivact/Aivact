// test-postgres starts an isolated native PostgreSQL cluster and runs the full suite.
// It requires initdb and pg_ctl on PATH and never uses an existing database or lab.
package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
)

func main() { os.Exit(run()) }
func run() int {
	for _, name := range []string{"initdb", "pg_ctl"} {
		if _, e := exec.LookPath(name); e != nil {
			fmt.Fprintln(os.Stderr, name+" required on PATH")
			return 2
		}
	}
	d, e := os.MkdirTemp("", "aivact-postgres-")
	if e != nil {
		fmt.Fprintln(os.Stderr, "Cannot create temporary cluster")
		return 2
	}
	defer os.RemoveAll(d)
	cmd := exec.Command("initdb", "-D", filepath.Join(d, "data"), "--auth-local=trust", "--auth-host=trust", "--username=aivact_test", "--no-locale", "--encoding=UTF8")
	if b, e := cmd.CombinedOutput(); e != nil {
		fmt.Fprintf(os.Stderr, "initdb: %v\n%s", e, b)
		return 2
	}
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		return 2
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	options := fmt.Sprintf("-h 127.0.0.1 -p %d -k %s", port, d)
	cmd = exec.Command("pg_ctl", "-D", filepath.Join(d, "data"), "-l", filepath.Join(d, "server.log"), "-o", options, "-w", "start")
	if b, e := cmd.CombinedOutput(); e != nil {
		fmt.Fprintf(os.Stderr, "pg_ctl: %v\n%s", e, b)
		return 2
	}
	defer func() {
		_ = exec.Command("pg_ctl", "-D", filepath.Join(d, "data"), "-m", "immediate", "-w", "stop").Run()
	}()
	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"-race", "-count=1", "./..."}
	}
	cmd = exec.Command("go", append([]string{"test"}, args...)...)
	cmd.Env = append(os.Environ(), fmt.Sprintf("AIVACT_TEST_POSTGRES_DSN=postgres://aivact_test@127.0.0.1:%d/postgres?sslmode=disable", port))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e = cmd.Run(); e != nil {
		return 1
	}
	return 0
}
