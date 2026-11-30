package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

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

	requireClient := func() (*client.Client, Config, error) {
		cfg := ResolveConfig(opts.HomeDir, opts.Env)
		if cfg.Token == "" {
			return nil, cfg, errors.New("not logged in. Run `kiosk login` or set KIOSK_TOKEN")
		}
		return client.New(cfg.APIBase).WithToken(cfg.Token), cfg, nil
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
		Short: "Log in through the browser or with an API token",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg := ResolveConfig(opts.HomeDir, opts.Env)
			apiBase := cfg.APIBase
			if loginHost != "" {
				norm, err := NormalizeAPIBase(loginHost)
				if err != nil {
					return err
				}
				apiBase = norm
			}

			tok := strings.TrimSpace(loginToken)
			if tok == "" && loginHost == "" {
				// Interactive fallback if stdin has data, else browser login
				reader := bufio.NewReader(opts.Stdin)
				if reader.Buffered() > 0 {
					line, _ := reader.ReadString('\n')
					if strings.TrimSpace(line) == "2" {
						rawURL, _ := reader.ReadString('\n')
						if norm, nErr := NormalizeAPIBase(rawURL); nErr == nil {
							apiBase = norm
						}
					}
				}
			}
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
			if err := SaveConfig(opts.HomeDir, Config{Token: tok, APIBase: apiBase}); err != nil {
				return err
			}
			email := ""
			if me.User != nil {
				email = me.User.Email
			}
			_, _ = fmt.Fprintf(stdout, "Logged in as %s (%s)\n", email, AppOriginFromAPIBase(apiBase))
			return nil
		},
	}
	loginCmd.Flags().StringVar(&loginToken, "token", "", "API token (kiosk_api_...)")
	loginCmd.Flags().StringVar(&loginHost, "host", "", "Kiosk server URL")
	rootCmd.AddCommand(loginCmd)

	// logout
	rootCmd.AddCommand(&cobra.Command{
		Use:   "logout",
		Short: "Remove the saved API token",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg := ResolveConfig(opts.HomeDir, opts.Env)
			if err := SaveConfig(opts.HomeDir, Config{Token: "", APIBase: cfg.APIBase}); err != nil {
				return err
			}
			_, _ = fmt.Fprintln(stdout, "Logged out.")
			return nil
		},
	})

	// whoami
	rootCmd.AddCommand(&cobra.Command{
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
			return writePrettyJSON(stdout, me)
		},
	})

	// orgs
	rootCmd.AddCommand(&cobra.Command{
		Use:   "orgs",
		Short: "List organizations you belong to",
		RunE: func(cmd *cobra.Command, _ []string) error {
			sdk, _, err := requireClient()
			if err != nil {
				return err
			}
			orgs, err := sdk.ListOrgs(cmd.Context())
			if err != nil {
				return err
			}
			return writePrettyJSON(stdout, map[string]any{"organizations": orgs})
		},
	})

	// publish
	var pubID, pubTitle string
	var pubForceNew, pubPublic, pubJSON bool
	publishCmd := &cobra.Command{
		Use:   "publish <file>",
		Short: "Publish or update an HTML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, cArgs []string) error {
			sdk, _, err := requireClient()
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

			targetID, isUpdate := ResolveIdentity(root, file, pubID, pubForceNew)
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

			if err := WriteMapping(root, key, PageMapping{ID: outID, URL: outURL}); err != nil {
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
	rootCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List pages in the active organization",
		RunE: func(cmd *cobra.Command, _ []string) error {
			sdk, _, err := requireClient()
			if err != nil {
				return err
			}
			res, err := sdk.ListPages(cmd.Context(), "")
			if err != nil {
				return err
			}
			return writePrettyJSON(stdout, res)
		},
	})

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
	templatesCmd := &cobra.Command{
		Use:   "templates",
		Short: "List style templates for the active organization",
		RunE: func(cmd *cobra.Command, _ []string) error {
			sdk, _, err := requireClient()
			if err != nil {
				return err
			}
			list, err := sdk.ListTemplates(cmd.Context(), tplCategory)
			if err != nil {
				return err
			}
			return writePrettyJSON(stdout, map[string]any{"templates": list})
		},
	}
	templatesCmd.Flags().StringVar(&tplCategory, "category", "", "Filter by category")
	rootCmd.AddCommand(templatesCmd)

	// template
	var tplVer int
	var tplHTMLOnly bool
	templateCmd := &cobra.Command{
		Use:   "template <slug>",
		Short: "Fetch a style template by slug (and optional version)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, cArgs []string) error {
			sdk, _, err := requireClient()
			if err != nil {
				return err
			}
			tpl, err := sdk.GetTemplate(cmd.Context(), cArgs[0], tplVer)
			if err != nil {
				return err
			}
			if tplHTMLOnly {
				_, _ = fmt.Fprintln(stdout, tpl.HTML)
				return nil
			}
			return writePrettyJSON(stdout, tpl)
		},
	}
	templateCmd.Flags().IntVar(&tplVer, "version", 0, "Specific template version")
	templateCmd.Flags().BoolVar(&tplHTMLOnly, "html", false, "Print only template HTML")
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
