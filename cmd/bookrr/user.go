package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/tehmaat/bookrr/internal/auth"
	"github.com/tehmaat/bookrr/internal/config"
	"github.com/tehmaat/bookrr/internal/store"
)

const userUsage = `Usage:
  bookrr user                              shows whether the login is active
  bookrr user set <name> [--password-stdin] sets the user and the password (asked twice)
  bookrr user reset                        removes the login: bookrr is open again
  bookrr user hash [--password-stdin]      prints the hash for BOOKRR_AUTH_PASSWORD_HASH

With Docker: docker exec -it bookrr bookrr user set admin
`

// runUser runs "bookrr user ...": the login saved in the database of
// BOOKRR_DATA_DIR, also while bookrr runs (issue #119).
func runUser(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cmd := ""
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet("bookrr user "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, userUsage) }
	fromStdin := fs.Bool("password-stdin", false, "read the password from the first line of the standard input")
	// The name may come before or after the flags.
	var name string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		name, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if name == "" && fs.NArg() > 0 {
		name = fs.Arg(0)
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "bookrr user:", err)
		return 1
	}

	if cmd == "hash" {
		password, err := readPassword(stdin, stderr, *fromStdin)
		if err != nil {
			return fail(err)
		}
		hash, err := auth.Hash(password)
		if err != nil {
			return fail(err)
		}
		fmt.Fprintln(stdout, hash)
		return 0
	}
	if cmd != "" && cmd != "set" && cmd != "reset" {
		fs.Usage()
		return 2
	}

	// Only the data folder is needed: an error elsewhere in the
	// configuration is not a reason to refuse.
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(stderr, "warning: configuration:", err)
	}
	if cfg.AuthUser != "" {
		fmt.Fprintf(stderr, "warning: the login is set in the environment (BOOKRR_AUTH_USER=%s): it wins over the one saved here until you remove it from the docker-compose.\n", cfg.AuthUser)
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		return fail(fmt.Errorf("database %s: %w", cfg.DBPath(), err))
	}
	defer st.Close()
	ctx := context.Background()

	switch cmd {
	case "":
		u, err := st.GetUser(ctx)
		if err != nil {
			return fail(err)
		}
		if u == nil {
			fmt.Fprintln(stdout, "No login saved: bookrr is open to whoever reaches it.")
		} else {
			fmt.Fprintf(stdout, "Login saved for %s (changed %s).\n", u.Username, u.UpdatedAt.Local().Format("2006-01-02 15:04"))
		}
		fmt.Fprint(stdout, "\n"+userUsage)
	case "set":
		name = strings.TrimSpace(name)
		if name == "" {
			fs.Usage()
			return 2
		}
		if err := auth.CheckUsername(name); err != nil {
			return fail(err)
		}
		password, err := readPassword(stdin, stderr, *fromStdin)
		if err != nil {
			return fail(err)
		}
		hash, err := auth.Hash(password)
		if err != nil {
			return fail(err)
		}
		if err := st.SetUser(ctx, name, hash); err != nil {
			return fail(err)
		}
		fmt.Fprintf(stdout, "Login set for %s: the sessions open before are closed.\n", name)
	case "reset":
		if err := st.DeleteUser(ctx); err != nil {
			return fail(err)
		}
		fmt.Fprintln(stdout, "Login removed: bookrr is open to whoever reaches it. Set a new one from Settings → Access or with: bookrr user set <name>")
	}
	return 0
}

// readPassword reads the password: the first line of stdin with
// --password-stdin, else twice from the terminal, without echo.
func readPassword(stdin io.Reader, stderr io.Writer, fromStdin bool) (string, error) {
	if fromStdin {
		line, err := bufio.NewReader(stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		password := strings.TrimRight(line, "\r\n")
		return password, auth.CheckPassword(password)
	}
	f, ok := stdin.(*os.File)
	if !ok || !term.IsTerminal(int(f.Fd())) {
		return "", errors.New("no terminal to type the password: use --password-stdin (with Docker, docker exec -it)")
	}
	ask := func(prompt string) (string, error) {
		fmt.Fprint(stderr, prompt)
		b, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(stderr)
		return string(b), err
	}
	password, err := ask("Password: ")
	if err != nil {
		return "", err
	}
	if err := auth.CheckPassword(password); err != nil {
		return "", err
	}
	again, err := ask("Password again: ")
	if err != nil {
		return "", err
	}
	if again != password {
		return "", errors.New("the two passwords are different")
	}
	return password, nil
}
