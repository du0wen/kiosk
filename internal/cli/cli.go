package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"unicode"

	"github.com/du0wen/kiosk/pkg/client"
	"github.com/spf13/cobra"
)

// Version is overridden at build time via -ldflags.
var Version = "2.0.0-dev"

type Options struct {
	HomeDir       string
	WorkDir       string
	Env           map[string]string
	Stdin         io.Reader
	BrowserOpener func(string) error
}

// Run executes the kiosk CLI with OS defaults and returns a process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	home, _ := os.UserHomeDir()
	wd, _ := os.Getwd()
	return RunWithEnv(args, Options{
		HomeDir:       home,
		WorkDir:       wd,
		Stdin:         os.Stdin,
		BrowserOpener: DefaultBrowserOpener,
	}, stdout, stderr)
}

func resolvePathFrom(cwd, target string) string {
	if filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(cwd, target)
}

func writePrettyJSON(w io.Writer, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", string(b))
	return err
}

func sanitizeTableCell(s string) string {
	mapped := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(mapped), " ")
}

type usageError struct{ err error }

func (u usageError) Error() string { return u.err.Error() }

// RunWithEnv executes the kiosk CLI using injectable environment and IO streams.
func RunWithEnv(args []string, opts Options, stdout, stderr io.Writer) int {
	if opts.BrowserOpener == nil {
		opts.BrowserOpener = DefaultBrowserOpener
	}
	if opts.Stdin == nil {
		opts.Stdin = strings.NewReader("")
	}

	rootCmd := &cobra.Command{
		Use:           "kiosk",
		Short:         "Publish self-contained HTML with Kiosk",
		Version:       Version,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)
	rootCmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return usageError{err: err}
	})

	var orgFlag string
	rootCmd.PersistentFlags().StringVar(&orgFlag, "org", "", "Organization (slug, name, or ID) to act as for this command")

	requireCreds := func() (Credentials, *client.Client, error) {
		creds, err := ResolveCredentials(opts.HomeDir, opts.Env, orgFlag)
		if err != nil {
			return creds, nil, err
		}
		return creds, client.New(creds.APIBase).WithToken(creds.Token), nil
	}
	requireClient := func() (*client.Client, Credentials, error) {
		creds, sdk, err := requireCreds()
		return sdk, creds, err
	}
	// ensureOrg fills in the organization for KIOSK_TOKEN credentials.
	ensureOrg := func(ctx context.Context, creds Credentials, sdk *client.Client) (Credentials, error) {
		if creds.OrgID != "" {
			return creds, nil
		}
		me, err := sdk.Me(ctx)
		if err != nil {
			return creds, err
		}
		if me.Organization != nil {
			creds.OrgID, creds.OrgSlug = me.Organization.ID, me.Organization.Slug
		}
		return creds, nil
	}

	// version
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print CLI version",
		Run: func(_ *cobra.Command, _ []string) {
			_, _ = fmt.Fprintf(stdout, "kiosk %s\n", Version)
		},
	})

	// login
	var loginToken, loginHost string
	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Log in to an organization through the browser or with an API token",
		Long:  "Log in to an organization. Each organization keeps its own token; logging in to another organization adds it and makes it active.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if orgFlag != "" {
				return usageError{err: errors.New("login does not accept --org; choose the organization on the authorization page")}
			}
			cfg := LoadConfig(opts.HomeDir)
			apiBase := DefaultLoginAPIBase(cfg, opts.Env)
			if loginHost != "" {
				norm, err := NormalizeAPIBase(loginHost)
				if err != nil {
					return err
				}
				apiBase = norm
			}

			tok := strings.TrimSpace(loginToken)
			if tok == "" {
				minted, err := BrowserLogin(cmd.Context(), apiBase, opts.BrowserOpener, stdout)
				if err != nil {
					return err
				}
				tok = minted
			}

			sdk := client.New(apiBase).WithToken(tok)
			me, err := sdk.Me(cmd.Context())
			if err != nil {
				return err
			}
			if me.Organization == nil || me.Organization.Slug == "" {
				return errors.New("token is not bound to an organization")
			}
			org := me.Organization
			email := ""
			if me.User != nil {
				email = me.User.Email
			}
			cfg.Profiles[org.Slug] = Profile{Token: tok, APIBase: apiBase, OrgID: org.ID, OrgSlug: org.Slug, OrgName: org.Name, Email: email}
			cfg.ActiveOrg = org.Slug
			if err := SaveConfig(opts.HomeDir, cfg); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdout, "Logged in as %s to %s (%s) at %s\n", email, org.Name, org.Slug, AppOriginFromAPIBase(apiBase))
			return nil
		},
	}
	loginCmd.Flags().StringVar(&loginToken, "token", "", "API token (kiosk_api_...)")
	loginCmd.Flags().StringVar(&loginHost, "host", "", "Kiosk server URL")
	rootCmd.AddCommand(loginCmd)

	// logout
	var logoutAll bool
	logoutCmd := &cobra.Command{
		Use:   "logout",
		Short: "Remove the saved token for the active organization (or --org / --all)",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg := LoadConfig(opts.HomeDir)
			var msg string
			switch {
			case logoutAll:
				cfg.Profiles = map[string]Profile{}
				cfg.ActiveOrg = ""
				msg = "Logged out of all organizations."
			case orgFlag != "":
				key, p, ok := cfg.FindProfile(orgFlag)
				if !ok {
					return fmt.Errorf("not logged in to organization %q", orgFlag)
				}
				delete(cfg.Profiles, key)
				if cfg.ActiveOrg == key {
					cfg.ActiveOrg = ""
				}
				msg = fmt.Sprintf("Logged out of %s (%s).", p.OrgName, p.OrgSlug)
			default:
				p, ok := cfg.Profiles[cfg.ActiveOrg]
				if !ok {
					_, _ = fmt.Fprintln(stdout, "Not logged in.")
					return nil
				}
				delete(cfg.Profiles, cfg.ActiveOrg)
				cfg.ActiveOrg = ""
				msg = fmt.Sprintf("Logged out of %s (%s).", p.OrgName, p.OrgSlug)
			}
			if err := SaveConfig(opts.HomeDir, cfg); err != nil {
				return err
			}
			_, _ = fmt.Fprintln(stdout, msg)
			if cfg.ActiveOrg == "" && len(cfg.Profiles) > 0 {
				_, _ = fmt.Fprintln(stdout, "No active organization. Run `kiosk use <org>` to choose one.")
			}
			return nil
		},
	}
	logoutCmd.Flags().BoolVar(&logoutAll, "all", false, "Log out of all organizations")
	rootCmd.AddCommand(logoutCmd)

	// use
	rootCmd.AddCommand(&cobra.Command{
		Use:   "use [org]",
		Short: "Show or switch the active organization",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, cArgs []string) error {
			cfg := LoadConfig(opts.HomeDir)
			if len(cArgs) == 0 {
				p, ok := cfg.Profiles[cfg.ActiveOrg]
				if !ok {
					return errors.New("no active organization. Run `kiosk login` or `kiosk use <org>`")
				}
				_, _ = fmt.Fprintf(stdout, "%s (%s) %s at %s\n", p.OrgSlug, p.OrgName, p.Email, AppOriginFromAPIBase(p.APIBase))
				return nil
			}
			key, p, ok := cfg.FindProfile(cArgs[0])
			if !ok {
				return fmt.Errorf("not logged in to organization %q. Run `kiosk login` and select it", cArgs[0])
			}
			cfg.ActiveOrg = key
			if err := SaveConfig(opts.HomeDir, cfg); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdout, "Switched to %s (%s).\n", p.OrgName, p.OrgSlug)
			return nil
		},
	})

	// whoami
	var whoamiJSON bool
	whoamiCmd := &cobra.Command{
		Use:   "whoami",
		Short: "Show the authenticated account and organization",
		RunE: func(cmd *cobra.Command, _ []string) error {
			sdk, _, err := requireClient()
			if err != nil {
				return err
			}
			me, err := sdk.Me(cmd.Context())
			if err != nil {
				return err
			}
			if whoamiJSON {
				return writePrettyJSON(stdout, me)
			}
			userText := "(unknown)"
			if me.User != nil {
				name := sanitizeTableCell(me.User.Name)
				email := sanitizeTableCell(me.User.Email)
				switch {
				case name != "" && email != "":
					userText = fmt.Sprintf("%s <%s>", name, email)
				case email != "":
					userText = email
				case name != "":
					userText = name
				}
			}
			table := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
			if _, err := fmt.Fprintf(table, "User:\t%s\n", userText); err != nil {
				return err
			}
			if me.Organization != nil {
				orgName := sanitizeTableCell(me.Organization.Name)
				orgSlug := sanitizeTableCell(me.Organization.Slug)
				orgText := ""
				switch {
				case orgName != "" && orgSlug != "":
					orgText = fmt.Sprintf("%s (%s)", orgName, orgSlug)
				case orgName != "":
					orgText = orgName
				case orgSlug != "":
					orgText = orgSlug
				}
				if orgText != "" {
					if _, err := fmt.Fprintf(table, "Organization:\t%s\n", orgText); err != nil {
						return err
					}
				}
			}
			if role := sanitizeTableCell(me.Role); role != "" {
				if _, err := fmt.Fprintf(table, "Role:\t%s\n", role); err != nil {
					return err
				}
			}
			if me.IsSystemAdmin {
				if _, err := fmt.Fprintln(table, "System Admin:\tyes"); err != nil {
					return err
				}
			}
			return table.Flush()
		},
	}
	whoamiCmd.Flags().BoolVar(&whoamiJSON, "json", false, "Output account info as JSON")
	rootCmd.AddCommand(whoamiCmd)

	// orgs
	var orgsJSON bool
	orgsCmd := &cobra.Command{
		Use:   "orgs",
		Short: "List organizations you belong to",
		RunE: func(cmd *cobra.Command, _ []string) error {
			creds, sdk, err := requireCreds()
			if err != nil {
				return err
			}
			if creds, err = ensureOrg(cmd.Context(), creds, sdk); err != nil {
				return err
			}
			orgs, err := sdk.ListOrgs(cmd.Context())
			if err != nil {
				return err
			}
			cfg := LoadConfig(opts.HomeDir)
			type orgEntry struct {
				client.OrganizationSummary
				LoggedIn bool `json:"loggedIn"`
				Current  bool `json:"current"`
			}
			entries := make([]orgEntry, 0, len(orgs))
			for _, o := range orgs {
				_, _, loggedIn := cfg.FindProfileByOrgID(o.ID)
				entries = append(entries, orgEntry{OrganizationSummary: o, LoggedIn: loggedIn, Current: o.ID == creds.OrgID})
			}
			if orgsJSON {
				return writePrettyJSON(stdout, map[string]any{"organizations": entries})
			}
			if len(entries) == 0 {
				_, err := fmt.Fprintln(stdout, "No organizations found.")
				return err
			}
			table := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
			if _, err := fmt.Fprintln(table, "CURRENT\tSLUG\tNAME\tROLE\tSTATUS"); err != nil {
				return err
			}
			for _, o := range entries {
				cur := ""
				if o.Current {
					cur = "*"
				}
				status := "not logged in"
				if o.LoggedIn {
					status = "logged in"
				}
				if _, err := fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", cur, sanitizeTableCell(o.Slug), sanitizeTableCell(o.Name), sanitizeTableCell(o.Role), status); err != nil {
					return err
				}
			}
			return table.Flush()
		},
	}
	orgsCmd.Flags().BoolVar(&orgsJSON, "json", false, "Output organization list as JSON")
	rootCmd.AddCommand(orgsCmd)

	// publish
	var pubID, pubTitle string
	var pubForceNew, pubPublic, pubJSON bool
	publishCmd := &cobra.Command{
		Use:   "publish <file>",
		Short: "Publish or update an HTML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, cArgs []string) error {
			creds, sdk, err := requireCreds()
			if err != nil {
				return err
			}
			file := resolvePathFrom(opts.WorkDir, cArgs[0])
			root := FindProjectRoot(opts.WorkDir)
			key, err := MappingKey(root, file)
			if err != nil {
				return err
			}
			rawHTML, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			title := pubTitle
			if title == "" {
				title = filepath.Base(file)
			}
			vis := ""
			if pubPublic {
				vis = "public"
			}
			if creds, err = ensureOrg(cmd.Context(), creds, sdk); err != nil {
				return err
			}

			targetID, isUpdate := ResolveIdentity(root, file, pubID, pubForceNew)
			if isUpdate && pubID == "" {
				// Keep "same file, same URL": update the page in the org it was published to.
				mapped := ReadState(root).Pages[key]
				if mapped.OrgID != "" && mapped.OrgID != creds.OrgID {
					if creds.Explicit || creds.FromEnv {
						return fmt.Errorf("%s was published to organization %q; use --org %s to update it, or --new to create a new page in %q", cArgs[0], mapped.OrgSlug, mapped.OrgSlug, creds.OrgSlug)
					}
					_, p, ok := LoadConfig(opts.HomeDir).FindProfileByOrgID(mapped.OrgID)
					if !ok {
						return fmt.Errorf("%s was published to organization %q, which you are not logged in to. Run `kiosk login` and select it, or use --new", cArgs[0], mapped.OrgSlug)
					}
					creds = p.Credentials(false)
					sdk = client.New(creds.APIBase).WithToken(creds.Token)
					_, _ = fmt.Fprintf(stderr, "(updating existing page in organization %s)\n", creds.OrgSlug)
				}
			}
			var outID, outURL string
			if isUpdate {
				res, uErr := sdk.UpdatePage(cmd.Context(), targetID, string(rawHTML), client.PublishOptions{Title: title, Visibility: vis})
				if uErr != nil {
					return uErr
				}
				outID, outURL = res.ID, res.URL
			} else {
				res, cErr := sdk.PublishPage(cmd.Context(), string(rawHTML), client.PublishOptions{Title: title, Visibility: vis})
				if cErr != nil {
					return cErr
				}
				outID, outURL = res.ID, res.URL
			}

			if err := WriteMapping(root, key, PageMapping{ID: outID, URL: outURL, OrgID: creds.OrgID, OrgSlug: creds.OrgSlug}); err != nil {
				return err
			}
			if pubJSON {
				b, _ := json.Marshal(map[string]string{"url": outURL})
				_, _ = fmt.Fprintf(stdout, "%s\n", string(b))
			} else {
				_, _ = fmt.Fprintln(stdout, outURL)
				if !pubPublic {
					_, _ = fmt.Fprintln(stderr, "(private to your org — add --public or use the console to share publicly)")
				}
			}
			return nil
		},
	}
	publishCmd.Flags().StringVar(&pubID, "id", "", "Explicit page ID to update")
	publishCmd.Flags().BoolVar(&pubForceNew, "new", false, "Create a new page ignoring .kiosk/pages.json")
	publishCmd.Flags().StringVar(&pubTitle, "title", "", "Page title")
	publishCmd.Flags().BoolVar(&pubPublic, "public", false, "Make page publicly accessible")
	publishCmd.Flags().BoolVar(&pubJSON, "json", false, "Output JSON {\"url\":\"...\"}")
	rootCmd.AddCommand(publishCmd)

	// share
	var sharePub, sharePriv bool
	shareCmd := &cobra.Command{
		Use:   "share <id>",
		Short: "Change a page's visibility",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, cArgs []string) error {
			if sharePub == sharePriv {
				return usageError{err: errors.New("specify exactly one of --public or --private")}
			}
			sdk, _, err := requireClient()
			if err != nil {
				return err
			}
			vis := "org"
			if sharePub {
				vis = "public"
			}
			res, err := sdk.PatchPage(cmd.Context(), cArgs[0], client.PagePatchRequest{Visibility: vis})
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdout, "%s (%s)\n", res.URL, res.Visibility)
			return nil
		},
	}
	shareCmd.Flags().BoolVar(&sharePub, "public", false, "Make page public")
	shareCmd.Flags().BoolVar(&sharePriv, "private", false, "Make page organization-private")
	rootCmd.AddCommand(shareCmd)

	// export
	var exportFmt, exportOut string
	exportCmd := &cobra.Command{
		Use:   "export <id>",
		Short: "Export a page as md, html, pdf, png, or jpeg",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, cArgs []string) error {
			sdk, _, err := requireClient()
			if err != nil {
				return err
			}
			fmtLower := strings.ToLower(strings.TrimSpace(exportFmt))
			if exportOut == "" && fmtLower != "md" && fmtLower != "html" {
				return fmt.Errorf("binary format %s needs -o <file>", fmtLower)
			}
			res, err := sdk.ExportPage(cmd.Context(), cArgs[0], fmtLower)
			if err != nil {
				return err
			}
			if exportOut != "" {
				dst := resolvePathFrom(opts.WorkDir, exportOut)
				if err := os.WriteFile(dst, res.Body, 0o644); err != nil {
					return err
				}
				_, _ = fmt.Fprintf(stdout, "Saved %s\n", exportOut)
				return nil
			}
			_, err = stdout.Write(res.Body)
			return err
		},
	}
	exportCmd.Flags().StringVar(&exportFmt, "format", "pdf", "Export format (md|html|pdf|png|jpeg)")
	exportCmd.Flags().StringVarP(&exportOut, "output", "o", "", "Output file path")
	rootCmd.AddCommand(exportCmd)

	// list
	var listJSON bool
	var listCursor string
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List pages in the active organization",
		RunE: func(cmd *cobra.Command, _ []string) error {
			sdk, _, err := requireClient()
			if err != nil {
				return err
			}
			res, err := sdk.ListPages(cmd.Context(), listCursor)
			if err != nil {
				return err
			}
			if listJSON {
				return writePrettyJSON(stdout, res)
			}
			if len(res.Pages) == 0 {
				_, err := fmt.Fprintln(stdout, "No pages found.")
				return err
			}

			table := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
			if _, err := fmt.Fprintln(table, "ID\tTITLE\tVISIBILITY\tURL"); err != nil {
				return err
			}
			for _, page := range res.Pages {
				title := ""
				if page.Title != nil {
					title = sanitizeTableCell(*page.Title)
				}
				if title == "" {
					title = "(untitled)"
				}
				if _, err := fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", page.ID, title, page.Visibility, page.URL); err != nil {
					return err
				}
			}
			if err := table.Flush(); err != nil {
				return err
			}
			if res.NextCursor != nil {
				_, err := fmt.Fprintf(stdout, "\nShowing %d of %d pages.\nNext cursor: %s\n", len(res.Pages), res.Total, *res.NextCursor)
				return err
			}
			return nil
		},
	}
	listCmd.Flags().StringVar(&listCursor, "cursor", "", "Fetch the next page using the previous result cursor")
	listCmd.Flags().BoolVar(&listJSON, "json", false, "Output page list as JSON")
	rootCmd.AddCommand(listCmd)

	// open
	rootCmd.AddCommand(&cobra.Command{
		Use:   "open <file>",
		Short: "Open the published URL mapped to a file",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, cArgs []string) error {
			root := FindProjectRoot(opts.WorkDir)
			file := resolvePathFrom(opts.WorkDir, cArgs[0])
			key, err := MappingKey(root, file)
			if err != nil {
				return err
			}
			mapped, ok := ReadState(root).Pages[key]
			if !ok || mapped.URL == "" {
				return fmt.Errorf("no published page mapped to %s. Publish it first (kiosk publish %s)", cArgs[0], cArgs[0])
			}
			_, _ = fmt.Fprintln(stdout, mapped.URL)
			_ = opts.BrowserOpener(mapped.URL)
			return nil
		},
	})

	// delete
	rootCmd.AddCommand(&cobra.Command{
		Use:   "delete <id>",
		Short: "Unpublish a page",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, cArgs []string) error {
			sdk, _, err := requireClient()
			if err != nil {
				return err
			}
			if err := sdk.DeletePage(cmd.Context(), cArgs[0]); err != nil {
				return err
			}
			_, _ = fmt.Fprintln(stdout, "Deleted.")
			return nil
		},
	})

	// install-skill
	var skillClaude, skillCodex bool
	skillCmd := &cobra.Command{
		Use:   "install-skill",
		Short: "Install the Kiosk skill for Claude Code and/or Codex",
		RunE: func(_ *cobra.Command, _ []string) error {
			root := FindProjectRoot(opts.WorkDir)
			written, err := InstallSkills(root, skillClaude, skillCodex)
			if err != nil {
				return err
			}
			for _, p := range written {
				_, _ = fmt.Fprintf(stdout, "Installed %s\n", p)
			}
			return nil
		},
	}
	skillCmd.Flags().BoolVar(&skillClaude, "claude", false, "Install Claude Code skill (.claude/skills/kiosk/SKILL.md)")
	skillCmd.Flags().BoolVar(&skillCodex, "codex", false, "Install Codex skill (.agents/skills/kiosk/SKILL.md)")
	rootCmd.AddCommand(skillCmd)

	// templates
	var tplCategory string
	var templatesJSON bool
	templatesCmd := &cobra.Command{
		Use:   "templates",
		Short: "List style guideline templates for the active organization",
		RunE: func(cmd *cobra.Command, _ []string) error {
			sdk, _, err := requireClient()
			if err != nil {
				return err
			}
			list, err := sdk.ListTemplates(cmd.Context(), tplCategory)
			if err != nil {
				return err
			}
			if templatesJSON {
				return writePrettyJSON(stdout, map[string]any{"templates": list})
			}
			if len(list) == 0 {
				_, err := fmt.Fprintln(stdout, "No templates found.")
				return err
			}
			table := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
			if _, err := fmt.Fprintln(table, "SLUG\tNAME\tCATEGORY\tVERSION\tDEFAULT\tDESCRIPTION"); err != nil {
				return err
			}
			for _, tpl := range list {
				name := sanitizeTableCell(tpl.Name)
				if name == "" {
					name = "-"
				}
				category := sanitizeTableCell(tpl.Category)
				if category == "" {
					category = "-"
				}
				def := ""
				if tpl.IsDefault {
					def = "yes"
				}
				desc := "-"
				if tpl.Description != nil {
					if clean := sanitizeTableCell(*tpl.Description); clean != "" {
						desc = clean
					}
				}
				if _, err := fmt.Fprintf(table, "%s\t%s\t%s\tv%d\t%s\t%s\n", sanitizeTableCell(tpl.Slug), name, category, tpl.Version, def, desc); err != nil {
					return err
				}
			}
			return table.Flush()
		},
	}
	templatesCmd.Flags().StringVar(&tplCategory, "category", "", "Filter by category")
	templatesCmd.Flags().BoolVar(&templatesJSON, "json", false, "Output template list as JSON")
	rootCmd.AddCommand(templatesCmd)

	// template
	var tplVer int
	var tplRawOnly, tplJSON bool
	templateCmd := &cobra.Command{
		Use:   "template <slug>",
		Short: "Fetch a Markdown style guideline template by slug (and optional version)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, cArgs []string) error {
			if tplRawOnly && tplJSON {
				return usageError{err: errors.New("cannot combine --raw and --json")}
			}
			sdk, _, err := requireClient()
			if err != nil {
				return err
			}
			tpl, err := sdk.GetTemplate(cmd.Context(), cArgs[0], tplVer)
			if err != nil {
				return err
			}
			if tplRawOnly {
				if tpl.PromptGuidelines != nil {
					_, _ = fmt.Fprintln(stdout, *tpl.PromptGuidelines)
				} else {
					_, _ = fmt.Fprintln(stdout, "")
				}
				return nil
			}
			if tplJSON {
				return writePrettyJSON(stdout, tpl)
			}
			table := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
			if name := sanitizeTableCell(tpl.Name); name != "" {
				if _, err := fmt.Fprintf(table, "Name:\t%s\n", name); err != nil {
					return err
				}
			}
			if _, err := fmt.Fprintf(table, "Slug:\t%s\n", sanitizeTableCell(tpl.Slug)); err != nil {
				return err
			}
			if cat := sanitizeTableCell(tpl.Category); cat != "" {
				if _, err := fmt.Fprintf(table, "Category:\t%s\n", cat); err != nil {
					return err
				}
			}
			if _, err := fmt.Fprintf(table, "Version:\tv%d\n", tpl.Version); err != nil {
				return err
			}
			def := "no"
			if tpl.IsDefault {
				def = "yes"
			}
			if _, err := fmt.Fprintf(table, "Default:\t%s\n", def); err != nil {
				return err
			}
			if tpl.Description != nil {
				if desc := sanitizeTableCell(*tpl.Description); desc != "" {
					if _, err := fmt.Fprintf(table, "Description:\t%s\n", desc); err != nil {
						return err
					}
				}
			}
			if err := table.Flush(); err != nil {
				return err
			}
			guidelines := "(no guidelines)"
			if tpl.PromptGuidelines != nil {
				if trimmed := strings.TrimRight(*tpl.PromptGuidelines, "\n"); trimmed != "" {
					guidelines = trimmed
				}
			}
			_, err = fmt.Fprintf(stdout, "\n%s\n", guidelines)
			return err
		},
	}
	templateCmd.Flags().IntVar(&tplVer, "version", 0, "Specific template version")
	templateCmd.Flags().BoolVar(&tplRawOnly, "raw", false, "Print only the Markdown style guidelines")
	templateCmd.Flags().BoolVar(&tplJSON, "json", false, "Output template details as JSON")
	rootCmd.AddCommand(templateCmd)

	rootCmd.SetArgs(args)
	err := rootCmd.ExecuteContext(context.Background())
	if err == nil {
		return 0
	}
	_, _ = fmt.Fprintf(stderr, "kiosk: %v\n", err)
	var uErr usageError
	if errors.As(err, &uErr) || strings.Contains(err.Error(), "unknown command") || strings.Contains(err.Error(), "accepts ") {
		return 2
	}
	return 1
}
