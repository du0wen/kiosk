package cli

import (
	"os"
	"path/filepath"
	"strings"
)

const claudeSkillMD = `---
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
4. Return the URL printed by the command to the user.

## Update

Run ` + "`kiosk publish <same-file.html>`" + ` again to update the same page at the same URL. The mapping is stored in ` + "`.kiosk/pages.json`" + `. Use ` + "`--new`" + ` to create another page or ` + "`--id <id>`" + ` to update a specific page.

## Constraints

- Maximum page size: 2 MB.
- Organization-private is the default visibility.
- A public page can be opened by anyone with its link. Do not publish secrets.
`

const codexMarker = "## Publishing HTML with Kiosk"

const codexSectionMD = `## Publishing HTML with Kiosk

Use the ` + "`kiosk`" + ` CLI to publish a self-contained HTML page to a shareable URL:
- Authenticate with ` + "`kiosk login`" + `, or configure ` + "`KIOSK_TOKEN`" + ` for headless or CI use.
- Inline all CSS, JavaScript, fonts, and images. Kiosk's strict CSP blocks external network access.
- Run ` + "`kiosk publish <file.html>`" + ` for an organization-private page.
- Add ` + "`--public`" + ` only when the user explicitly wants anyone with the link to access it.
- Return the printed URL. Re-running the command for the same file updates the same URL.
- Maximum page size is 2 MB. Never publish secrets.
`

func InstallSkills(root string, claudeFlag, codexFlag bool) ([]string, error) {
	both := !claudeFlag && !codexFlag
	var written []string

	if both || claudeFlag {
		target := filepath.Join(root, ".claude", "skills", "kiosk", "SKILL.md")
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(target, []byte(claudeSkillMD), 0o644); err != nil {
			return nil, err
		}
		written = append(written, target)
	}

	if both || codexFlag {
		target := filepath.Join(root, "AGENTS.md")
		existingBytes, _ := os.ReadFile(target)
		existing := string(existingBytes)
		if !strings.Contains(existing, codexMarker) {
			sep := ""
			if existing != "" {
				if strings.HasSuffix(existing, "\n") {
					sep = "\n"
				} else {
					sep = "\n\n"
				}
			}
			if err := os.WriteFile(target, []byte(existing+sep+codexSectionMD), 0o644); err != nil {
				return nil, err
			}
		}
		written = append(written, target)
	}

	return written, nil
}
