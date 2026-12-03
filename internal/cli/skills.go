package cli

import (
	"os"
	"path/filepath"
)

const kioskSkillMD = `---
name: kiosk
description: Publish a self-contained HTML page to a shareable Kiosk URL. Use when the user wants to share a generated HTML page, report, or visualization.
---

# Publish to Kiosk

Publish a self-contained HTML page with the ` + "`kiosk`" + ` CLI.

## Prerequisites

- The ` + "`kiosk`" + ` CLI is installed and authenticated.
- Run ` + "`kiosk login`" + ` once to authenticate in the browser, or set ` + "`KIOSK_TOKEN`" + ` for headless or CI use.
- If publishing fails with an authentication error, ask the user to run ` + "`kiosk login`" + ` or configure ` + "`KIOSK_TOKEN`" + `.

## Publish

1. Write one self-contained HTML file. Inline all CSS, JavaScript, fonts, and images. Kiosk's strict CSP blocks external network requests, scripts, styles, images, fetch calls, and form posts.
2. Run ` + "`kiosk publish <file.html>`" + ` for an organization-private page.
3. Add ` + "`--public`" + ` only when the user explicitly wants anyone with the link to access it.
4. Pages go to the active organization (` + "`kiosk use`" + ` shows it). Add ` + "`--org <slug>`" + ` only when the user names another organization they have logged in to; ` + "`kiosk orgs`" + ` lists them.
5. Return the URL printed by the command to the user.

## Update

Run ` + "`kiosk publish <same-file.html>`" + ` again to update the same page at the same URL. The mapping is stored in ` + "`.kiosk/pages.json`" + `. Use ` + "`--new`" + ` to create another page or ` + "`--id <id>`" + ` to update a specific page.

## Organization Style Templates

Only when the user explicitly asks to follow an organization template or style guide:
1. Run ` + "`kiosk templates`" + ` to list available style guide slugs in the active organization.
2. Run ` + "`kiosk template <slug> --raw`" + ` to read the Markdown style guidelines, and follow those visual and structural constraints when generating the HTML.

## Constraints

- Maximum page size: 2 MB.
- Organization-private is the default visibility.
- A public page can be opened by anyone with its link. Do not publish secrets.
`

func InstallSkills(root string, claudeFlag, codexFlag bool) ([]string, error) {
	both := !claudeFlag && !codexFlag
	var dirs []string
	if both || claudeFlag {
		dirs = append(dirs, ".claude")
	}
	if both || codexFlag {
		dirs = append(dirs, ".agents")
	}

	var written []string
	for _, dir := range dirs {
		target := filepath.Join(root, dir, "skills", "kiosk", "SKILL.md")
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(target, []byte(kioskSkillMD), 0o644); err != nil {
			return nil, err
		}
		written = append(written, target)
	}
	return written, nil
}
