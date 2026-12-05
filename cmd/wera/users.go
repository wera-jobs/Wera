// Command dispatch for `wera users`: account administration from the
// server shell (create accounts, reset passwords, grant admin).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"

	"wera/internal/auth"
	"wera/internal/config"
	"wera/internal/scoring"
	"wera/internal/store"
)

const usersUsage = `usage:
  wera users list
  wera users create --email E [--name N] [--admin]   prints a generated password
  wera users passwd --email E                       prints a new generated password
  wera users admin --email E [--revoke]
  wera users mfa-reset --email E                    removes their authenticator (a lost phone)
  wera users update --email E [--new-email X] [--name N]
  wera users import-profile --email E --file profile/E.md
  wera users export-profile --email E [--file profile/E.md]   stdout without --file
  wera users budget --email E --usd 20               monthly inference budget`

// runUsers implements `wera users ...`.
func runUsers(ctx context.Context, args []string) error {
	if len(args) < 1 {
		return errors.New(usersUsage)
	}
	sub, args := args[0], args[1:]
	fs := flag.NewFlagSet("users "+sub, flag.ContinueOnError)
	email := fs.String("email", "", "account email")
	name := fs.String("name", "", "display name")
	admin := fs.Bool("admin", false, "grant admin")
	revoke := fs.Bool("revoke", false, "revoke admin instead of granting it")
	newEmail := fs.String("new-email", "", "update: the new email")
	file := fs.String("file", "", "import-profile: markdown file to use as the profile text; export-profile: where to write it")
	usd := fs.Float64("usd", -1, "budget: monthly inference budget in USD")
	if err := fs.Parse(args); err != nil {
		return err
	}

	env, err := config.LoadEnv()
	if err != nil {
		return err
	}
	pool, err := store.Open(ctx, env.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if sub == "list" {
		rows, err := pool.Query(ctx, `
			SELECT id, email, name, is_admin, created_at::date::text, COALESCE(last_login_at::date::text, '-')
			FROM users ORDER BY id`)
		if err != nil {
			return err
		}
		defer rows.Close()
		fmt.Printf("%-4s %-32s %-20s %-6s %-11s %s\n", "id", "email", "name", "admin", "created", "last login")
		for rows.Next() {
			var u store.User
			var created, last string
			if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.IsAdmin, &created, &last); err != nil {
				return err
			}
			fmt.Printf("%-4d %-32s %-20s %-6v %-11s %s\n", u.ID, u.Email, u.Name, u.IsAdmin, created, last)
		}
		return rows.Err()
	}

	norm, err := auth.NormalizeEmail(*email)
	if err != nil {
		return fmt.Errorf("--email: %w", err)
	}
	switch sub {
	case "create":
		pw, hash, err := newPassword()
		if err != nil {
			return err
		}
		u, err := store.CreateUser(ctx, pool, norm, *name, hash, *admin)
		if err != nil {
			return err
		}
		fmt.Printf("created user %d (%s, admin=%v)\npassword: %s\n", u.ID, u.Email, u.IsAdmin, pw)
	case "passwd":
		u, err := store.UserByEmail(ctx, pool, norm)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("no user with email %s", norm)
		} else if err != nil {
			return err
		}
		pw, hash, err := newPassword()
		if err != nil {
			return err
		}
		if err := store.SetPassword(ctx, pool, u.ID, hash, ""); err != nil {
			return err
		}
		fmt.Printf("new password for %s (all their sessions were ended): %s\n", u.Email, pw)
	case "admin":
		tag, err := pool.Exec(ctx, `UPDATE users SET is_admin = $2 WHERE lower(email) = $1`, norm, !*revoke)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("no user with email %s", norm)
		}
		fmt.Printf("%s admin=%v\n", norm, !*revoke)
	case "mfa-reset":
		u, err := store.UserByEmail(ctx, pool, norm)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("no user with email %s", norm)
		} else if err != nil {
			return err
		}
		if err := store.ResetTOTP(ctx, pool, u.ID); err != nil {
			return err
		}
		fmt.Printf("%s: authenticator removed; they set up a new one at their next admin sign-in\n", u.Email)
	case "update":
		u, err := store.UserByEmail(ctx, pool, norm)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("no user with email %s", norm)
		} else if err != nil {
			return err
		}
		if *newEmail != "" {
			ne, err := auth.NormalizeEmail(*newEmail)
			if err != nil {
				return fmt.Errorf("--new-email: %w", err)
			}
			if _, err := pool.Exec(ctx, `UPDATE users SET email = $2 WHERE id = $1`, u.ID, ne); err != nil {
				return err
			}
			u.Email = ne
		}
		if *name != "" {
			if _, err := pool.Exec(ctx, `UPDATE users SET name = $2 WHERE id = $1`, u.ID, *name); err != nil {
				return err
			}
		}
		fmt.Printf("updated user %d (%s)\n", u.ID, u.Email)
	case "budget":
		if *usd < 0 {
			return errors.New("budget needs --usd")
		}
		u, err := store.UserByEmail(ctx, pool, norm)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("no user with email %s", norm)
		} else if err != nil {
			return err
		}
		if err := store.SetBudget(ctx, pool, u.ID, *usd); err != nil {
			return err
		}
		b, err := store.UserBudget(ctx, pool, u.ID)
		if err != nil {
			return err
		}
		fmt.Printf("%s: budget $%.2f/month, spent $%.4f this month\n", u.Email, b.MonthlyUSD, b.SpentUSD)
	case "import-profile":
		u, err := store.UserByEmail(ctx, pool, norm)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("no user with email %s", norm)
		} else if err != nil {
			return err
		}
		md, err := os.ReadFile(*file) //nolint:gosec // an admin CLI flag naming a local file
		if err != nil {
			return fmt.Errorf("--file: %w", err)
		}
		prof, err := store.GetProfile(ctx, pool, u.ID)
		if err != nil {
			return err
		}
		var prefs config.Preferences
		var answers []byte
		if prof != nil {
			prefs, answers = prof.Preferences, prof.Answers
		}
		hash := scoring.ProfileHash(md)
		if err := store.SaveProfile(ctx, pool, u.ID, string(md), hash, prefs, answers); err != nil {
			return err
		}
		fmt.Printf("profile for %s set from %s (hash %s)\n", u.Email, *file, hash[:12])
	case "export-profile":
		u, err := store.UserByEmail(ctx, pool, norm)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("no user with email %s", norm)
		} else if err != nil {
			return err
		}
		prof, err := store.GetProfile(ctx, pool, u.ID)
		if err != nil {
			return err
		}
		if prof == nil || prof.Markdown == "" {
			return fmt.Errorf("%s has no profile yet", u.Email)
		}
		return writeProfile(os.Stdout, *file, prof.Markdown)
	default:
		return errors.New(usersUsage)
	}
	return nil
}

// writeProfile writes profile markdown to path (owner-only: it holds a
// resume), refusing to overwrite a file, or to out when path is "".
func writeProfile(out io.Writer, path, md string) error {
	if !strings.HasSuffix(md, "\n") {
		md += "\n"
	}
	if path == "" {
		_, err := io.WriteString(out, md)
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // an admin CLI flag naming a local file
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s exists; move it away or pick another --file", path)
	} else if err != nil {
		return fmt.Errorf("--file: %w", err)
	}
	if _, err := io.WriteString(f, md); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "wrote %s (%d bytes)\n", path, len(md))
	return nil
}

// newPassword generates a random password and its hash.
func newPassword() (pw, hash string, err error) {
	if pw, err = auth.RandomPassword(); err != nil {
		return "", "", err
	}
	hash, err = auth.HashPassword(pw)
	return pw, hash, err
}
