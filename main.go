package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"text/tabwriter"

	"github.com/joho/godotenv"
)

const usage = `usage: disco <group> <action> [args]

groups:
  want         operate on the wantlist
  collection   operate on the collection

actions:
  add <id>     add a release by ID
  rm  <id>     remove a release by ID
  list         print all releases in the group

env:
  DISCOGS_TOKEN        required; personal access token
  DISCOGS_USER_AGENT   optional; overrides the default User-Agent
`

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		fmt.Fprintln(os.Stderr, "error: load .env:", err)
		os.Exit(1)
	}

	if len(os.Args) < 3 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	group, action := os.Args[1], os.Args[2]
	rest := os.Args[3:]

	token := os.Getenv("DISCOGS_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "error: DISCOGS_TOKEN not set")
		os.Exit(2)
	}
	client := NewClient(token, os.Getenv("DISCOGS_USER_AGENT"))

	username, err := client.Identity()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: identity:", err)
		os.Exit(1)
	}

	var runErr error
	switch group {
	case "want":
		runErr = runWant(client, username, action, rest)
	case "collection":
		runErr = runCollection(client, username, action, rest)
	default:
		fmt.Fprintf(os.Stderr, "error: unknown group %q\n\n", group)
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if runErr != nil {
		fmt.Fprintln(os.Stderr, "error:", runErr)
		os.Exit(1)
	}
}

func runWant(c *Client, username, action string, args []string) error {
	switch action {
	case "add":
		id, err := parseID(args)
		if err != nil {
			return err
		}
		if err := c.AddToWantlist(username, id, ""); err != nil {
			return err
		}
		fmt.Printf("added %d to wantlist\n", id)
		return nil
	case "rm":
		id, err := parseID(args)
		if err != nil {
			return err
		}
		if err := c.DeleteFromWantlist(username, id); err != nil {
			return err
		}
		fmt.Printf("removed %d from wantlist\n", id)
		return nil
	case "list":
		items, err := c.Wantlist(username)
		if err != nil {
			return err
		}
		printReleases(items)
		return nil
	default:
		return fmt.Errorf("unknown action %q for want (use add, rm, list)", action)
	}
}

func runCollection(c *Client, username, action string, args []string) error {
	switch action {
	case "add":
		id, err := parseID(args)
		if err != nil {
			return err
		}
		if err := c.AddToCollection(username, id, 0); err != nil {
			return err
		}
		fmt.Printf("added %d to collection\n", id)
		return nil
	case "rm":
		id, err := parseID(args)
		if err != nil {
			return err
		}
		n, err := c.DeleteFromCollection(username, id)
		if err != nil {
			return err
		}
		if n == 0 {
			fmt.Printf("no instances of %d in collection\n", id)
		} else {
			fmt.Printf("removed %d (%d instance(s)) from collection\n", id, n)
		}
		return nil
	case "list":
		items, err := c.Collection(username)
		if err != nil {
			return err
		}
		printReleases(items)
		return nil
	default:
		return fmt.Errorf("unknown action %q for collection (use add, rm, list)", action)
	}
}

func parseID(args []string) (int, error) {
	if len(args) == 0 {
		return 0, errors.New("missing release ID")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, fmt.Errorf("invalid release ID %q: %w", args[0], err)
	}
	if id <= 0 {
		return 0, fmt.Errorf("release ID must be positive, got %d", id)
	}
	return id, nil
}

func printReleases(items []ReleaseDetail) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tARTIST\tTITLE\tYEAR\tFORMAT\tLABEL\tGENRE\tADDED")
	for _, r := range items {
		year := ""
		if r.Year > 0 {
			year = strconv.Itoa(r.Year)
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			r.ReleaseID, r.Artist, r.Title, year, r.Format, r.Label, r.Genre, r.Added)
	}
	tw.Flush()
}
