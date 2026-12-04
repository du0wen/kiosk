import { api, formatBytes, formatDateTime, type MeResponse, type StorageProfile } from "../api.ts";
import {
  actionMenu,
  brandHeaderPreview,
  el,
  emptyState,
  icon,
  languageSelect,
  openModal,
  quotaMeter,
  segmentedTabs,
  selectBox,
  settingRow,
  tableCard,
  toast,
  toggleSwitch,
  type MenuAction,
} from "../dom.ts";
import { t } from "../i18n.ts";
import { navigate } from "../router.ts";

function templateCategoryLabel(category: string): string {
  const map: Record<string, string> = {
    report: t("settings.catReport"),
    proposal: t("settings.catProposal"),
    dashboard: t("settings.catDashboard"),
    doc: t("settings.catDoc"),
    deck: t("settings.catDeck"),
    custom: t("settings.catCustom"),
  };
  return map[category] ?? category;
}

export async function renderSettingsView(
  container: HTMLElement,
  tab: string,
  me: MeResponse,
  refreshShell: () => Promise<void>,
): Promise<void> {
  const orgId = me.organization?.id || "";
  const canEdit = me.role === "owner" || me.role === "admin";

  const tabItems: Array<[string, string, string]> = [
    ["general", t("settings.general"), "/settings/general"],
    ["branding", t("settings.branding"), "/settings/branding"],
    ["templates", t("settings.templates"), "/settings/templates"],
    ["tokens", t("settings.tokens"), "/settings/tokens"],
    ["audit", t("settings.audit"), "/settings/audit"],
  ];
  if (me.isSystemAdmin) {
    tabItems.push(["storage", t("settings.storageTab"), "/admin/storage"]);
  }
  const tabsNav = segmentedTabs(tabItems, tab);

  const body = el("div", { className: "form-stack" });
  container.replaceChildren(
    el(
      "div",
      { className: "page-header" },
      el("div", { className: "page-title-group" }, el("h1", null, t("settings.title")), el("p", null, t("settings.subtitle"))),
    ),
    tabsNav,
    body,
  );

  if (tab === "branding") {
    const { settings } = await api.getSettings();
    const initialColor = settings.themeColor || "#c96442";
    const preview = brandHeaderPreview(settings.organizationName, t("settings.previewSampleTitle"), initialColor);
    const colorIn = el("input", {
      type: "text",
      value: initialColor,
      disabled: !canEdit,
      onInput: () => preview.setColor(colorIn.value.trim()),
    });
    const wmTextIn = el("input", {
      type: "text",
      value: settings.exportWatermark || "",
      placeholder: settings.organizationName,
      disabled: !canEdit,
    });
    const modeSel = selectBox(
      [
        { value: "off", label: t("settings.wmOff") },
        { value: "footer", label: t("settings.wmFooter") },
        { value: "fullpage", label: t("settings.wmFullpage") },
      ],
      settings.watermarkMode,
      { disabled: !canEdit, ariaLabel: t("settings.watermarkMode") },
    );
    const scopeSel = selectBox(
      [
        { value: "org_only", label: t("settings.wmScopeOrg") },
        { value: "all", label: t("settings.wmScopeAll") },
      ],
      settings.watermarkScope,
      { disabled: !canEdit, ariaLabel: t("settings.watermarkScope") },
    );
    const opacityIn = el("input", {
      type: "number",
      min: 4,
      max: 25,
      value: String(settings.watermarkOpacity),
      disabled: !canEdit,
    });
    const viewerToggle = toggleSwitch(settings.watermarkIncludeViewer, !canEdit);

    body.append(
      el(
        "form",
        {
          className: "card",
          onSubmit: async (e) => {
            e.preventDefault();
            try {
              await api.updateSettings({
                themeColor: colorIn.value,
                exportWatermark: wmTextIn.value,
                watermarkMode: modeSel.getValue() as "off" | "footer" | "fullpage",
                watermarkScope: scopeSel.getValue() as "org_only" | "all",
                watermarkOpacity: Number(opacityIn.value),
                watermarkIncludeViewer: viewerToggle.input.checked,
              });
              toast(t("settings.savedToast"), "success");
            } catch (err) {
              toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
            }
          },
        },
        el("div", { className: "field" }, el("label", null, t("settings.previewLabel")), preview.root),
        el(
          "div",
          { className: "form-grid-2" },
          el("div", { className: "field" }, el("label", null, t("settings.brandColor")), colorIn),
          el("div", { className: "field" }, el("label", null, t("settings.watermarkText")), wmTextIn),
        ),
        el(
          "div",
          { className: "form-grid-2" },
          el("div", { className: "field" }, el("label", null, t("settings.watermarkMode")), modeSel.root),
          el("div", { className: "field" }, el("label", null, t("settings.watermarkScope")), scopeSel.root),
        ),
        el("div", { className: "field" }, el("label", null, t("settings.watermarkOpacity")), opacityIn),
        settingRow(t("settings.wmIncludeViewerTitle"), t("settings.wmIncludeViewerDesc"), viewerToggle.root),
        canEdit ? el("div", null, el("button", { type: "submit", className: "btn btn-primary" }, t("common.save"))) : null,
      ),
    );
    return;
  }

  if (tab === "templates") {
    const { templates } = await api.listTemplates();
    const openTplViewModal = async (slug: string) => {
      const tpl = await api.getTemplate(slug);
      const close = openModal(
        tpl.name,
        el(
          "div",
          { className: "form-stack" },
          el(
            "div",
            { className: "tpl-meta-row" },
            el("code", null, tpl.slug),
            el("span", { className: "badge" }, templateCategoryLabel(tpl.category)),
            el("span", { className: "tabular cell-muted" }, `v${tpl.version}`),
          ),
          tpl.description ? el("p", { className: "cell-muted" }, tpl.description) : null,
          el("pre", { className: "tpl-guidelines-view" }, tpl.promptGuidelines || ""),
          el(
            "div",
            { className: "modal-actions" },
            el(
              "button",
              {
                type: "button",
                className: "btn",
                onClick: () => {
                  void navigator.clipboard?.writeText(tpl.promptGuidelines || "");
                  toast(t("common.copied"), "success");
                },
              },
              icon("copy"),
              t("common.copy"),
            ),
            canEdit
              ? el(
                  "button",
                  {
                    type: "button",
                    className: "btn btn-primary",
                    onClick: () => {
                      close();
                      void openTplModal(tpl.slug);
                    },
                  },
                  t("common.edit"),
                )
              : null,
          ),
        ),
      );
    };

    const openTplModal = async (slug?: string) => {
      const existing = slug ? await api.getTemplate(slug) : null;
      const slugIn = el("input", {
        type: "text",
        value: existing?.slug || "",
        placeholder: "weekly-brief",
        disabled: !!existing,
        required: true,
      });
      const nameIn = el("input", { type: "text", value: existing?.name || "", required: true });
      const catSel = selectBox(
        ["report", "proposal", "dashboard", "doc", "deck", "custom"].map((c) => ({
          value: c,
          label: templateCategoryLabel(c),
        })),
        existing?.category || "report",
        { ariaLabel: t("settings.tplCategory") },
      );
      const descIn = el("input", { type: "text", value: existing?.description || "" });
      const guideIn = el("textarea", {
        rows: 12,
        value: existing?.promptGuidelines || "",
        placeholder: t("settings.tplGuidelinesPlaceholder"),
        required: true,
      });

      const close = openModal(
        existing ? `${t("common.edit")} · ${existing.slug}` : t("settings.newTemplate"),
        el(
          "form",
          {
            className: "form-stack",
            onSubmit: async (ev) => {
              ev.preventDefault();
              const payload = {
                slug: slugIn.value,
                name: nameIn.value,
                category: catSel.getValue(),
                description: descIn.value,
                promptGuidelines: guideIn.value,
              };
              if (existing) {
                await api.updateTemplate(existing.slug, payload);
              } else {
                await api.createTemplate(payload);
              }
              close();
              await renderSettingsView(container, tab, me, refreshShell);
            },
          },
          el(
            "div",
            { className: "form-grid-2" },
            el("div", { className: "field" }, el("label", null, t("settings.tplSlug")), slugIn),
            el("div", { className: "field" }, el("label", null, t("settings.tplCategory")), catSel.root),
          ),
          el(
            "div",
            { className: "form-grid-2" },
            el("div", { className: "field" }, el("label", null, t("settings.tplName")), nameIn),
            el("div", { className: "field" }, el("label", null, t("settings.tplDescription")), descIn),
          ),
          el("div", { className: "field" }, el("label", null, t("settings.tplGuidelines")), guideIn),
          el("button", { type: "submit", className: "btn btn-primary" }, t("common.save")),
        ),
      );
    };

    const openTplVersionsModal = async (slug: string, currentVer: number) => {
      const { versions } = await api.listTemplateVersions(slug);
      const close = openModal(
        `${t("pages.history")} · ${slug}`,
        tableCard(
          el(
            "table",
            null,
            el(
              "thead",
              null,
              el(
                "tr",
                null,
                el("th", null, t("settings.colVersion")),
                el("th", null, t("pages.colTime")),
                el("th", null, t("common.status")),
                el("th", null, ""),
              ),
            ),
            el(
              "tbody",
              null,
              ...versions.map((ver) => {
                const isCurrent = ver.versionNumber === currentVer;
                return el(
                  "tr",
                  null,
                  el("td", { className: "tabular" }, `v${ver.versionNumber}`),
                  el("td", { className: "tabular cell-muted" }, formatDateTime(ver.createdAt)),
                  el("td", null, isCurrent ? el("span", { className: "badge badge-success" }, t("pages.currentBadge")) : ""),
                  el(
                    "td",
                    null,
                    isCurrent || !canEdit
                      ? null
                      : el(
                          "div",
                          { className: "cell-actions" },
                          el(
                            "button",
                            {
                              type: "button",
                              className: "btn btn-sm",
                              onClick: async () => {
                                await api.restoreTemplateVersion(slug, ver.versionNumber);
                                close();
                                toast(t("pages.restoredToast"), "success");
                                await renderSettingsView(container, tab, me, refreshShell);
                              },
                            },
                            t("pages.restore"),
                          ),
                        ),
                  ),
                );
              }),
            ),
          ),
        ),
      );
    };

    const importBtn = el(
      "button",
      {
        type: "button",
        className: "btn",
        onClick: async () => {
          const res = await api.importStarters();
          toast(t("settings.importedToast", { count: res.importedCount }), "success");
          await renderSettingsView(container, tab, me, refreshShell);
        },
      },
      t("settings.importStarters"),
    );

    if (canEdit) {
      body.append(
        el(
          "div",
          { className: "inline-bar" },
          el("button", { type: "button", className: "btn btn-primary", onClick: () => void openTplModal() }, icon("plus"), t("settings.newTemplate")),
          importBtn,
        ),
      );
    }

    if (templates.length === 0) {
      body.append(emptyState("pages", t("settings.tplEmptyTitle"), t("settings.tplEmptyDesc"), canEdit ? importBtn : undefined));
      return;
    }

    body.append(
      tableCard(
        el(
          "table",
          null,
          el(
            "thead",
            null,
            el(
              "tr",
              null,
              el("th", null, t("settings.tplSlug")),
              el("th", null, t("settings.tplName")),
              el("th", null, t("settings.tplCategory")),
              el("th", null, t("settings.colVersion")),
              el("th", null, ""),
            ),
          ),
          el(
            "tbody",
            null,
            ...templates.map((tpl) => {
              const tplActions: MenuAction[] = [
                { label: t("common.view"), onSelect: () => void openTplViewModal(tpl.slug) },
              ];
              if (canEdit) {
                tplActions.push({ label: t("common.edit"), onSelect: () => void openTplModal(tpl.slug) });
              }
              tplActions.push({ label: t("pages.history"), onSelect: () => void openTplVersionsModal(tpl.slug, tpl.version) });
              if (canEdit) {
                tplActions.push({
                  label: t("common.delete"),
                  danger: true,
                  onSelect: async () => {
                    await api.deleteTemplate(tpl.slug);
                    await renderSettingsView(container, tab, me, refreshShell);
                  },
                });
              }
              return el(
                "tr",
                null,
                el("td", null, el("code", null, tpl.slug)),
                el(
                  "td",
                  null,
                  el(
                    "button",
                    {
                      type: "button",
                      className: "link-btn",
                      onClick: () => void openTplViewModal(tpl.slug),
                    },
                    tpl.name,
                  ),
                ),
                el("td", null, el("span", { className: "badge" }, templateCategoryLabel(tpl.category))),
                el("td", { className: "tabular cell-muted" }, `v${tpl.version}`),
                el(
                  "td",
                  null,
                  el("div", { className: "cell-actions" }, actionMenu(tplActions)),
                ),
              );
            }),
          ),
        ),
      ),
    );
    return;
  }

  if (tab === "tokens") {
    const { tokens } = await api.listTokens();
    const nameIn = el("input", {
      type: "text",
      className: "inline-bar-grow",
      placeholder: t("settings.tokenNamePlaceholder"),
      required: true,
    });
    const expSel = selectBox(
      [
        { value: "90", label: t("settings.exp90") },
        { value: "30", label: t("settings.exp30") },
        { value: "365", label: t("settings.exp365") },
        { value: "never", label: t("settings.expNever") },
      ],
      "90",
      { className: "toolbar-select", ariaLabel: t("common.status") },
    );

    body.append(
      el(
        "form",
        {
          className: "card",
          onSubmit: async (e) => {
            e.preventDefault();
            const days = expSel.getValue() === "never" ? null : Number(expSel.getValue());
            const created = await api.createToken(
              nameIn.value,
              ["identity:read", "pages:read", "pages:write", "pages:export"],
              days,
            );
            openModal(
              t("settings.tokenOnceTitle"),
              el(
                "div",
                { className: "form-stack" },
                el("p", { className: "cell-muted" }, t("settings.tokenOnceHint")),
                el("div", { className: "token-secret-box" }, created.token),
                el(
                  "button",
                  {
                    type: "button",
                    className: "btn btn-primary",
                    onClick: () => {
                      void navigator.clipboard?.writeText(created.token);
                      toast(t("common.copied"), "success");
                    },
                  },
                  icon("copy"),
                  t("common.copy"),
                ),
              ),
            );
            await renderSettingsView(container, tab, me, refreshShell);
          },
        },
        el(
          "div",
          { className: "inline-bar" },
          nameIn,
          expSel.root,
          el("button", { type: "submit", className: "btn btn-primary" }, t("settings.createTokenBtn")),
        ),
      ),
      tokens.length === 0
        ? emptyState("settings", t("common.empty"), t("settings.tokenNamePlaceholder"))
        : tableCard(
            el(
              "table",
              null,
              el(
                "thead",
                null,
                el(
                  "tr",
                  null,
                  el("th", null, t("settings.colTokenName")),
                  el("th", null, t("settings.colFingerprint")),
                  el("th", null, t("settings.colScopes")),
                  el("th", null, t("common.status")),
                  el("th", null, ""),
                ),
              ),
              el(
                "tbody",
                null,
                ...tokens.map((tok) =>
                  el(
                    "tr",
                    null,
                    el("td", null, tok.name),
                    el("td", null, el("code", null, tok.tokenFingerprint)),
                    el("td", { className: "cell-muted" }, tok.scopes.join(", ")),
                    el(
                      "td",
                      null,
                      tok.revokedAt
                        ? el("span", { className: "badge badge-warn" }, t("settings.revoked"))
                        : el("span", { className: "badge badge-success" }, t("settings.active")),
                    ),
                    el(
                      "td",
                      null,
                      tok.revokedAt
                        ? null
                        : el(
                            "div",
                            { className: "cell-actions" },
                            el(
                              "button",
                              {
                                type: "button",
                                className: "btn btn-sm btn-danger",
                                onClick: async () => {
                                  await api.revokeToken(tok.id);
                                  await renderSettingsView(container, tab, me, refreshShell);
                                },
                              },
                              t("settings.revokeBtn"),
                            ),
                          ),
                    ),
                  ),
                ),
              ),
            ),
          ),
    );
    return;
  }

  if (tab === "audit") {
    const { logs } = await api.listAuditLogs();
    if (logs.length === 0) {
      body.append(emptyState("shield", t("common.empty"), ""));
      return;
    }
    body.append(
      tableCard(
        el(
          "table",
          null,
          el(
            "thead",
            null,
            el(
              "tr",
              null,
              el("th", null, t("pages.colTime")),
              el("th", null, t("settings.colActor")),
              el("th", null, t("settings.colAction")),
              el("th", null, t("settings.colTarget")),
              el("th", null, t("settings.colSummary")),
            ),
          ),
          el(
            "tbody",
            null,
            ...logs.map((l) =>
              el(
                "tr",
                null,
                el("td", { className: "tabular cell-muted" }, formatDateTime(l.createdAt)),
                el("td", null, l.actorEmail || l.actorUserId || "—"),
                el("td", null, el("code", null, l.action)),
                el("td", null, l.targetId ? el("code", null, l.targetId) : "—"),
                el("td", { className: "cell-muted" }, l.summary || "—"),
              ),
            ),
          ),
        ),
      ),
    );
    return;
  }

  // General & Security
  const isOwner = me.role === "owner";
  const [{ settings, usage, quotas }, membersRes] = await Promise.all([
    api.getSettings(),
    isOwner ? api.listMembers(orgId) : Promise.resolve({ members: [], invitations: [] }),
  ]);
  const orgNameIn = el("input", { type: "text", value: settings.organizationName, disabled: !canEdit, required: true });
  const pubToggle = toggleSwitch(settings.allowPublicPages, !canEdit);
  const expToggle = toggleSwitch(settings.allowMemberExport, !canEdit);

  body.append(
    el(
      "div",
      { className: "card" },
      el("div", { className: "card-title" }, t("settings.langSection")),
      settingRow(t("settings.langTitle"), t("settings.langDesc"), languageSelect("md", "right")),
    ),
    el(
      "form",
      {
        className: "card",
        onSubmit: async (e) => {
          e.preventDefault();
          await api.renameOrg(orgId, orgNameIn.value);
          await api.updateSettings({
            allowPublicPages: pubToggle.input.checked,
            allowMemberExport: expToggle.input.checked,
          });
          await refreshShell();
          toast(t("settings.savedToast"), "success");
        },
      },
      el("div", { className: "card-title" }, t("settings.workspaceSection")),
      el("div", { className: "field" }, el("label", null, t("settings.workspaceName")), orgNameIn),
      el("div", { className: "card-title" }, t("settings.securitySection")),
      el(
        "div",
        null,
        settingRow(t("settings.allowPublicTitle"), t("settings.allowPublicDesc"), pubToggle.root),
        settingRow(t("settings.allowExportTitle"), t("settings.allowExportDesc"), expToggle.root),
      ),
      canEdit ? el("div", null, el("button", { type: "submit", className: "btn btn-primary" }, t("common.save"))) : null,
    ),
    el(
      "div",
      { className: "card" },
      el("div", { className: "card-title" }, t("settings.quotaSection")),
      el(
        "div",
        { className: "quota-grid" },
        quotaMeter(t("settings.quotaPages"), `${usage.pageCount} / ${quotas.maxPages}`, usage.pageCount / Math.max(1, quotas.maxPages)),
        quotaMeter(
          t("settings.quotaStorage"),
          `${formatBytes(usage.storageBytes)} / ${formatBytes(quotas.maxStorageBytes)}`,
          usage.storageBytes / Math.max(1, quotas.maxStorageBytes),
        ),
        quotaMeter(t("settings.quotaMembers"), `${usage.memberCount} / ${quotas.maxMembers}`, usage.memberCount / Math.max(1, quotas.maxMembers)),
        quotaMeter(
          t("settings.quotaTokens"),
          `${usage.activeTokenCount} / ${quotas.maxActiveTokens}`,
          usage.activeTokenCount / Math.max(1, quotas.maxActiveTokens),
        ),
      ),
    ),
  );

  if (isOwner) {
    const adminCandidates = membersRes.members.filter((m) => m.role === "admin" && m.status !== "disabled" && m.userId !== me.user?.id);
    const candidateSel =
      adminCandidates.length > 0
        ? selectBox(
            adminCandidates.map((c) => ({
              value: c.userId,
              label: c.name ? `${c.name} (${c.email})` : c.email,
            })),
            adminCandidates[0].userId,
            { className: "danger-select", align: "right", ariaLabel: t("settings.transferTitle") },
          )
        : null;

    const transferRow = candidateSel
      ? settingRow(
          t("settings.transferTitle"),
          t("settings.transferDesc"),
          el(
            "div",
            { className: "danger-transfer-controls" },
            candidateSel.root,
            el(
              "button",
              {
                type: "button",
                className: "btn",
                onClick: async () => {
                  try {
                    await api.transferOrg(orgId, candidateSel.getValue());
                    toast(t("settings.transferredToast"), "success");
                    await refreshShell();
                    await renderSettingsView(container, tab, me, refreshShell);
                  } catch (err) {
                    toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
                  }
                },
              },
              t("settings.transferBtn"),
            ),
          ),
        )
      : settingRow(
          t("settings.transferTitle"),
          t("settings.transferNoAdmin"),
          el("a", { className: "btn btn-sm", href: "/members" }, t("nav.members")),
        );

    const openDeleteOrgModal = () => {
      const confirmIn = el("input", {
        type: "text",
        placeholder: settings.organizationName,
        required: true,
      });
      const close = openModal(
        t("settings.deleteOrgTitle"),
        el(
          "form",
          {
            className: "form-stack",
            onSubmit: async (ev) => {
              ev.preventDefault();
              try {
                await api.deleteOrg(orgId, confirmIn.value.trim());
                close();
                toast(t("settings.deletedOrgToast"), "success");
                await refreshShell();
                navigate("/pages", true);
              } catch (err) {
                toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
              }
            },
          },
          el("div", { className: "field" }, el("label", null, t("settings.deleteOrgPrompt", { name: settings.organizationName })), confirmIn),
          el("button", { type: "submit", className: "btn btn-danger" }, t("settings.deleteOrgBtn")),
        ),
      );
    };

    body.append(
      el(
        "div",
        { className: "card card-danger" },
        el("div", { className: "danger-card-head" }, icon("shield"), el("div", { className: "card-title" }, t("settings.dangerSection"))),
        el(
          "div",
          { className: "danger-card-body" },
          transferRow,
          settingRow(
            t("settings.deleteOrgTitle"),
            t("settings.deleteOrgDesc"),
            el("button", { type: "button", className: "btn btn-danger", onClick: openDeleteOrgModal }, t("settings.deleteOrgBtn")),
          ),
        ),
      ),
    );
  }
}

function healthStatusLabel(raw: string): string {
  const map: Record<string, string> = {
    ok: t("admin.statusOk"),
    ready: t("admin.statusOk"),
    healthy: t("admin.statusHealthy"),
    unverified: t("admin.statusUnverified"),
    disabled: t("admin.statusDisabled"),
    degraded: t("admin.statusDegraded"),
    error: t("admin.statusError"),
  };
  return map[raw] ?? raw;
}

function providerLabel(provider: string): string {
  const map: Record<string, string> = {
    filesystem: t("admin.providerFilesystem"),
    s3: t("admin.providerS3"),
    vercel_blob: t("admin.providerVercel"),
  };
  return map[provider] ?? provider;
}

function storageDestination(p: StorageProfile): string {
  if (p.provider === "s3") {
    const bucket = String(p.config?.bucket ?? "");
    const endpoint = String(p.config?.endpoint ?? "");
    return endpoint ? `${endpoint} / ${bucket}` : `s3://${bucket}`;
  }
  if (p.provider === "vercel_blob") {
    const endpoint = String(p.config?.endpoint ?? "");
    return endpoint || "Vercel Blob";
  }
  return String(p.config?.rootPath ?? "");
}

function migrationKindLabel(kind: string): string {
  const map: Record<string, string> = {
    backfill: t("admin.migKindBackfill"),
    repoint: t("admin.migKindRepoint"),
    orphan_scan: t("admin.migKindOrphanScan"),
    purge: t("admin.migKindPurge"),
    orphan_delete: t("admin.migKindOrphanDelete"),
  };
  return map[kind] ?? kind;
}

function migrationStatusLabel(st: string): string {
  const map: Record<string, string> = {
    pending: t("admin.migStatusPending"),
    running: t("admin.migStatusRunning"),
    completed: t("admin.migStatusCompleted"),
    completed_with_failures: t("admin.migStatusPartial"),
    failed: t("admin.migStatusFailed"),
  };
  return map[st] ?? st;
}

function reportCategoryLabel(cat: string): string {
  const map: Record<string, string> = {
    phishing: t("report.catPhishing"),
    malware: t("report.catMalware"),
    copyright: t("report.catCopyright"),
    other: t("report.catOther"),
  };
  return map[cat] ?? cat;
}

function reportStatusLabel(st: string): string {
  const map: Record<string, string> = {
    pending: t("report.statusOpen"),
    open: t("report.statusOpen"),
    resolved: t("report.statusResolved"),
    dismissed: t("report.statusDismissed"),
  };
  return map[st] ?? st;
}

export async function renderAdminView(container: HTMLElement, section: string): Promise<void> {
  const activeSection = ["overview", "storage", "reports", "recycle"].includes(section) ? section : "overview";
  const nav = segmentedTabs(
    [
      ["overview", t("admin.tabOverview"), "/admin/overview"],
      ["storage", t("admin.tabStorage"), "/admin/storage"],
      ["reports", t("admin.tabReports"), "/admin/reports"],
      ["recycle", t("admin.tabRecycle"), "/admin/recycle"],
    ],
    activeSection,
  );
  const body = el("div", { className: "form-stack" });
  container.replaceChildren(
    el(
      "div",
      { className: "page-header" },
      el("div", { className: "page-title-group" }, el("h1", null, t("admin.title")), el("p", null, t("admin.subtitle"))),
    ),
    nav,
    body,
  );

  if (activeSection === "overview") {
    const [readiness, signupPolicy, { profiles }] = await Promise.all([
      api.getReadiness(),
      api.getSignupPolicy(),
      api.listStorageProfiles(),
    ]);

    const signupSwitch = toggleSwitch(signupPolicy.allowPublicSignup, false, async (next) => {
      await api.setSignupPolicy(next);
      toast(t("settings.savedToast"), "success");
    });

    const formatLatency = (ms?: number) => {
      if (ms === undefined || ms <= 0) return t("admin.metricSubMs");
      return `${ms} ms`;
    };

    const toneOf = (st?: string): "ok" | "warn" | "err" | "off" => {
      if (!st || st === "disabled") return "off";
      if (st === "ok" || st === "ready" || st === "healthy") return "ok";
      if (st === "degraded") return "warn";
      return "err";
    };

    const pillLabelOf = (tone: "ok" | "warn" | "err" | "off") => {
      if (tone === "ok") return t("admin.pillOnline");
      if (tone === "warn") return t("admin.pillDegraded");
      if (tone === "err") return t("admin.pillOutage");
      return t("admin.pillOptional");
    };

    const makeHealthCard = (
      title: string,
      tone: "ok" | "warn" | "err" | "off",
      metric: string,
      meta: string,
      mutedMetric = false,
    ) =>
      el(
        "div",
        { className: "health-card" },
        el(
          "div",
          { className: "health-card-top" },
          el("span", { className: "health-card-title" }, title),
          el(
            "span",
            { className: `status-pill status-pill-${tone}` },
            el("span", { className: `status-dot status-dot-${tone}` }),
            pillLabelOf(tone),
          ),
        ),
        el("div", { className: `health-card-metric ${mutedMetric ? "health-card-metric-muted" : ""}` }, metric),
        el("div", { className: "health-card-meta", title: meta }, meta),
      );

    const dbDep = readiness.dependencies.database;
    const storageDep = readiness.dependencies.storage;
    const renderDep = readiness.dependencies.render;
    const defaultProf = profiles.find((p) => p.isDefault) ?? profiles[0];
    const totalObjs = profiles.reduce((acc, p) => acc + (p.objectCount ?? 0), 0);

    const dbTone = toneOf(dbDep?.status ?? "ok");
    const storageTone = toneOf(storageDep?.status ?? "ok");
    const renderTone = toneOf(renderDep?.status ?? "disabled");
    const overallTone = toneOf(readiness.status);

    const bannerTitle =
      overallTone === "ok"
        ? t("admin.bannerHealthy")
        : overallTone === "warn"
          ? t("admin.bannerDegraded")
          : t("admin.bannerUnavailable");
    const nowText = formatDateTime(new Date().toISOString());

    body.append(
      el(
        "div",
        { className: "health-banner" },
        el(
          "div",
          { className: "health-banner-main" },
          el("span", { className: `status-dot status-dot-${overallTone}` }),
          el(
            "div",
            { className: "health-banner-copy" },
            el("strong", null, bannerTitle),
            el("span", null, t("admin.bannerCheckedAt", { time: nowText })),
          ),
        ),
        el(
          "button",
          {
            type: "button",
            className: "btn btn-sm",
            onClick: async () => {
              await renderAdminView(container, "overview");
              toast(t("admin.probesRefreshed"), "success");
            },
          },
          t("admin.refreshProbesBtn"),
        ),
      ),
      el(
        "div",
        { className: "health-grid" },
        makeHealthCard(
          t("admin.depDatabase"),
          dbTone,
          dbTone === "err" ? t("admin.pillOutage") : formatLatency(dbDep?.latencyMs),
          dbTone === "err" ? t("admin.metaDbError") : t("admin.metaDbReady"),
        ),
        makeHealthCard(
          t("admin.depStorage"),
          storageTone,
          storageTone === "err" ? t("admin.pillOutage") : formatLatency(storageDep?.latencyMs),
          t("admin.metaStorageReady", {
            name: defaultProf?.name ?? providerLabel("filesystem"),
            count: totalObjs,
          }),
        ),
        makeHealthCard(
          t("admin.depRender"),
          renderTone,
          renderTone === "off" ? t("admin.metricOptional") : formatLatency(renderDep?.latencyMs),
          renderTone === "off" ? t("admin.metaRenderOff") : t("admin.metaRenderReady"),
          renderTone === "off",
        ),
        makeHealthCard(
          t("admin.depIsolation"),
          "ok",
          t("admin.metricIsolated"),
          t("admin.metaIsolationReady"),
        ),
      ),
      el(
        "div",
        { className: "card" },
        el("div", { className: "card-title" }, t("admin.policySectionTitle")),
        settingRow(t("admin.allowSignupTitle"), t("admin.allowSignupDesc"), signupSwitch.root),
      ),
    );
    return;
  }

  if (activeSection === "recycle") {
    const drawRecycle = async (qStr = "") => {
      body.replaceChildren(el("p", { className: "cell-muted" }, t("common.loading")));
      const { pages } = await api.listAdminDeletedPages(qStr);
      const searchIn = el("input", {
        type: "text",
        className: "toolbar-search",
        value: qStr,
        placeholder: t("admin.recycleSearch"),
      });

      body.replaceChildren(
        el(
          "form",
          {
            className: "toolbar",
            onSubmit: (e) => {
              e.preventDefault();
              void drawRecycle(searchIn.value.trim());
            },
          },
          searchIn,
          el("button", { type: "submit", className: "btn" }, t("common.filter")),
          el("span", { className: "toolbar-meta" }, t("pages.showingCount", { count: pages.length })),
        ),
        pages.length === 0
          ? emptyState("pages", t("admin.recycleEmptyTitle"), t("admin.recycleEmptyDesc"))
          : tableCard(
              el(
                "table",
                null,
                el(
                  "thead",
                  null,
                  el(
                    "tr",
                    null,
                    el("th", null, t("pages.colPage")),
                    el("th", null, t("admin.colWorkspace")),
                    el("th", null, t("common.status")),
                    el("th", null, t("admin.colReason")),
                    el("th", null, t("pages.colUpdated")),
                    el("th", null, ""),
                  ),
                ),
                el(
                  "tbody",
                  null,
                  ...pages.map((p) => {
                    const isBlocked = p.state === "blocked";
                    const detail = isBlocked
                      ? p.blockedReason || "—"
                      : p.deletedByEmail || "—";
                    const ts = p.deletedAt || p.blockedAt || p.updatedAt;
                    return el(
                      "tr",
                      null,
                      el(
                        "td",
                        null,
                        el(
                          "div",
                          { className: "page-cell" },
                          el("strong", null, p.title || p.publicId),
                          el("div", null, el("code", null, p.publicId)),
                        ),
                      ),
                      el("td", { className: "cell-muted" }, p.organizationName),
                      el(
                        "td",
                        null,
                        el(
                          "span",
                          { className: `badge ${isBlocked ? "badge-danger" : "badge-warn"}` },
                          isBlocked ? t("admin.stateBlocked") : t("admin.stateDeleted"),
                        ),
                      ),
                      el("td", { className: "cell-muted" }, detail),
                      el("td", { className: "tabular cell-muted" }, formatDateTime(ts)),
                      el(
                        "td",
                        null,
                        el(
                          "div",
                          { className: "cell-actions" },
                          el(
                            "button",
                            {
                              type: "button",
                              className: "btn btn-sm btn-primary",
                              onClick: async () => {
                                try {
                                  await api.adminRestorePage(p.publicId);
                                  toast(t("admin.restoredOk"), "success");
                                  await drawRecycle(searchIn.value.trim());
                                } catch (err) {
                                  toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
                                }
                              },
                            },
                            t("admin.restoreBtn"),
                          ),
                        ),
                      ),
                    );
                  }),
                ),
              ),
            ),
      );
    };
    await drawRecycle();
    return;
  }

  if (activeSection === "reports") {
    const { reports } = await api.listAdminReports();
    const pubIdIn = el("input", {
      type: "text",
      className: "inline-bar-grow",
      placeholder: t("admin.unpublishPlaceholder"),
      required: true,
    });
    body.append(
      el(
        "form",
        {
          className: "card",
          onSubmit: async (e) => {
            e.preventDefault();
            const res = await api.adminUnpublish(pubIdIn.value, "admin_console_takedown");
            toast(res.ok ? t("admin.takedownOk") : t("common.empty"), res.ok ? "success" : "error");
          },
        },
        el(
          "div",
          { className: "setting-copy" },
          el("strong", null, t("admin.takedownSectionTitle")),
          el("span", null, t("admin.takedownSectionDesc")),
        ),
        el("div", { className: "inline-bar" }, pubIdIn, el("button", { type: "submit", className: "btn btn-danger" }, t("admin.unpublishBtn"))),
      ),
      reports.length === 0
        ? emptyState("shield", t("common.empty"), "")
        : tableCard(
            el(
              "table",
              null,
              el(
                "thead",
                null,
                el(
                  "tr",
                  null,
                  el("th", null, t("report.pageUrl")),
                  el("th", null, t("report.category")),
                  el("th", null, t("report.details")),
                  el("th", null, t("common.status")),
                  el("th", null, ""),
                ),
              ),
              el(
                "tbody",
                null,
                ...reports.map((r) =>
                  el(
                    "tr",
                    null,
                    el("td", null, r.pageUrl),
                    el("td", null, reportCategoryLabel(r.category)),
                    el("td", { className: "cell-muted" }, r.details),
                    el("td", null, el("span", { className: "badge" }, reportStatusLabel(r.status))),
                    el(
                      "td",
                      null,
                      el(
                        "div",
                        { className: "cell-actions" },
                        actionMenu([
                          {
                            label: t("admin.resolveBtn"),
                            onSelect: async () => {
                              await api.updateAdminReport(r.id, "resolved");
                              await renderAdminView(container, section);
                            },
                          },
                          {
                            label: t("admin.dismissBtn"),
                            onSelect: async () => {
                              await api.updateAdminReport(r.id, "dismissed");
                              await renderAdminView(container, section);
                            },
                          },
                        ]),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
    );
    return;
  }

  const [{ profiles }, { migrations }] = await Promise.all([
    api.listStorageProfiles(),
    api.listStorageMigrations(),
  ]);

  const openStorageModal = (existing?: StorageProfile) => {
    const initialProvider = existing?.provider ?? "s3";
    const cfg = existing?.config ?? {};

    const nameIn = el("input", {
      type: "text",
      value: existing?.name ?? "",
      placeholder: t("admin.storageNamePlaceholder"),
      required: true,
    });

    const s3RegionIn = el("input", { type: "text", value: String(cfg.region ?? "auto") });
    const s3BucketIn = el("input", { type: "text", value: String(cfg.bucket ?? "") });
    const s3EndpointIn = el("input", {
      type: "url",
      value: String(cfg.endpoint ?? ""),
      placeholder: t("admin.s3EndpointPlaceholder"),
    });
    const s3ForcePath = toggleSwitch(Boolean(cfg.forcePathStyle), false);
    const s3AccessKeyIn = el("input", {
      type: "text",
      placeholder: existing ? t("admin.secretKeepPlaceholder") : "",
    });
    const s3SecretKeyIn = el("input", {
      type: "password",
      placeholder: existing ? t("admin.secretKeepPlaceholder") : "",
    });
    const s3SessionTokenIn = el("input", {
      type: "password",
      placeholder: existing ? t("admin.secretKeepPlaceholder") : "",
    });

    const blobTokenIn = el("input", {
      type: "password",
      placeholder: existing ? t("admin.secretKeepPlaceholder") : "",
    });
    const blobEndpointIn = el("input", { type: "url", value: String(cfg.endpoint ?? "") });

    const rootPathIn = el("input", {
      type: "text",
      value: String(cfg.rootPath ?? ""),
      placeholder: "/var/lib/kiosk/storage",
    });

    const providerFields = el("div", { className: "form-stack" });

    const drawProviderFields = (prov: string) => {
      s3RegionIn.required = prov === "s3";
      s3BucketIn.required = prov === "s3";
      s3AccessKeyIn.required = prov === "s3" && !existing;
      s3SecretKeyIn.required = prov === "s3" && !existing;
      blobTokenIn.required = prov === "vercel_blob" && !existing;
      rootPathIn.required = prov === "filesystem";

      if (prov === "s3") {
        providerFields.replaceChildren(
          el(
            "div",
            { className: "form-grid-2" },
            el("div", { className: "field" }, el("label", null, t("admin.s3Region")), s3RegionIn),
            el("div", { className: "field" }, el("label", null, t("admin.s3Bucket")), s3BucketIn),
          ),
          el("div", { className: "field" }, el("label", null, t("admin.s3Endpoint")), s3EndpointIn),
          settingRow(t("admin.s3ForcePathTitle"), t("admin.s3ForcePathDesc"), s3ForcePath.root),
          el(
            "div",
            { className: "form-grid-2" },
            el("div", { className: "field" }, el("label", null, t("admin.s3AccessKey")), s3AccessKeyIn),
            el("div", { className: "field" }, el("label", null, t("admin.s3SecretKey")), s3SecretKeyIn),
          ),
          el("div", { className: "field" }, el("label", null, t("admin.s3SessionToken")), s3SessionTokenIn),
        );
      } else if (prov === "vercel_blob") {
        providerFields.replaceChildren(
          el("div", { className: "field" }, el("label", null, t("admin.blobToken")), blobTokenIn),
          el("div", { className: "field" }, el("label", null, t("admin.s3Endpoint")), blobEndpointIn),
        );
      } else {
        providerFields.replaceChildren(
          el("div", { className: "field" }, el("label", null, t("admin.rootPath")), rootPathIn),
        );
      }
    };

    const provSel = selectBox(
      [
        { value: "s3", label: t("admin.providerS3") },
        { value: "vercel_blob", label: t("admin.providerVercel") },
        { value: "filesystem", label: t("admin.providerFilesystem") },
      ],
      initialProvider,
      {
        disabled: Boolean(existing),
        ariaLabel: t("admin.colProvider"),
        onChange: (next) => drawProviderFields(next),
      },
    );
    drawProviderFields(initialProvider);

    const close = openModal(
      existing ? `${t("admin.editStorageTitle")} · ${existing.name}` : t("admin.newStorageBtn"),
      el(
        "form",
        {
          className: "form-stack",
          onSubmit: async (ev) => {
            ev.preventDefault();
            const prov = provSel.getValue() as "s3" | "vercel_blob" | "filesystem";
            let nextCfg: Record<string, unknown> = {};
            let nextCreds: Record<string, unknown> | undefined;

            if (prov === "s3") {
              nextCfg = {
                region: s3RegionIn.value.trim() || "auto",
                bucket: s3BucketIn.value.trim(),
                endpoint: s3EndpointIn.value.trim(),
                forcePathStyle: s3ForcePath.input.checked,
              };
              const creds: Record<string, unknown> = {};
              if (s3AccessKeyIn.value.trim()) creds.accessKeyId = s3AccessKeyIn.value.trim();
              if (s3SecretKeyIn.value.trim()) creds.secretAccessKey = s3SecretKeyIn.value.trim();
              if (s3SessionTokenIn.value.trim()) creds.sessionToken = s3SessionTokenIn.value.trim();
              if (!existing || Object.keys(creds).length > 0) {
                nextCreds = creds;
              }
            } else if (prov === "vercel_blob") {
              nextCfg = { endpoint: blobEndpointIn.value.trim() };
              if (!existing || blobTokenIn.value.trim()) {
                nextCreds = { token: blobTokenIn.value.trim() };
              }
            } else {
              nextCfg = { rootPath: rootPathIn.value.trim() };
              if (!existing) nextCreds = {};
            }

            try {
              if (existing) {
                await api.updateStorageProfile(existing.id, {
                  name: nameIn.value.trim(),
                  config: nextCfg,
                  credentials: nextCreds,
                });
              } else {
                await api.createStorageProfile({
                  name: nameIn.value.trim(),
                  provider: prov,
                  config: nextCfg,
                  credentials: nextCreds ?? {},
                });
              }
              close();
              toast(t("admin.storageSaved"), "success");
              await renderAdminView(container, section);
            } catch (err) {
              toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
            }
          },
        },
        el(
          "div",
          { className: "form-grid-2" },
          el("div", { className: "field" }, el("label", null, t("admin.storageName")), nameIn),
          el("div", { className: "field" }, el("label", null, t("admin.colProvider")), provSel.root),
        ),
        providerFields,
        el("button", { type: "submit", className: "btn btn-primary" }, t("common.save")),
      ),
    );
  };

  const openMigrationModal = () => {
    const defaultSrc = profiles.find((p) => p.isDefault)?.id ?? profiles[0]?.id ?? "";
    const defaultDst = profiles.find((p) => !p.isDefault)?.id ?? profiles[0]?.id ?? "";
    const kindSel = selectBox(
      [
        { value: "backfill", label: t("admin.migKindBackfill") },
        { value: "repoint", label: t("admin.migKindRepoint") },
        { value: "purge", label: t("admin.migKindPurge") },
        { value: "orphan_scan", label: t("admin.migKindOrphanScan") },
      ],
      "backfill",
      { ariaLabel: t("admin.migKindLabel") },
    );
    const profileOpts = profiles.map((p) => ({ value: p.id, label: `${p.name} (${providerLabel(p.provider)})` }));
    const srcSel = selectBox(profileOpts, defaultSrc, { ariaLabel: t("admin.migSourceLabel") });
    const dstSel = selectBox(profileOpts, defaultDst, { ariaLabel: t("admin.migTargetLabel") });

    const close = openModal(
      t("admin.newMigrationBtn"),
      el(
        "form",
        {
          className: "form-stack",
          onSubmit: async (ev) => {
            ev.preventDefault();
            try {
              await api.createStorageMigration({
                kind: kindSel.getValue(),
                sourceProfileId: srcSel.getValue(),
                targetProfileId: dstSel.getValue(),
              });
              close();
              toast(t("admin.migStarted"), "success");
              await renderAdminView(container, section);
            } catch (err) {
              toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
            }
          },
        },
        el("div", { className: "field" }, el("label", null, t("admin.migKindLabel")), kindSel.root),
        el(
          "div",
          { className: "form-grid-2" },
          el("div", { className: "field" }, el("label", null, t("admin.migSourceLabel")), srcSel.root),
          el("div", { className: "field" }, el("label", null, t("admin.migTargetLabel")), dstSel.root),
        ),
        el("button", { type: "submit", className: "btn btn-primary" }, t("admin.newMigrationBtn")),
      ),
    );
  };

  const profileById = new Map(profiles.map((p) => [p.id, p.name]));

  body.append(
    el(
      "div",
      { className: "section-bar" },
      el(
        "div",
        { className: "section-copy" },
        el("h2", null, t("admin.storageSectionTitle")),
        el("p", null, t("admin.storageSectionDesc")),
      ),
      el(
        "button",
        {
          type: "button",
          className: "btn btn-primary",
          onClick: () => openStorageModal(),
        },
        icon("plus"),
        t("admin.newStorageBtn"),
      ),
    ),
    tableCard(
      el(
        "table",
        null,
        el(
          "thead",
          null,
          el(
            "tr",
            null,
            el("th", null, t("admin.colProfile")),
            el("th", null, t("admin.colDestination")),
            el("th", null, t("admin.colUsage")),
            el("th", null, t("common.status")),
            el("th", null, t("admin.colState")),
            el("th", null, ""),
          ),
        ),
        el(
          "tbody",
          null,
          ...profiles.map((p) => {
            const menuActions: MenuAction[] = [
              {
                label: t("common.edit"),
                onSelect: () => openStorageModal(p),
              },
            ];
            if (!p.enabled) {
              menuActions.push({
                label: t("admin.enableBtn"),
                onSelect: async () => {
                  try {
                    await api.operateStorageProfile(p.id, "enable");
                    await renderAdminView(container, section);
                  } catch (err) {
                    toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
                  }
                },
              });
            }
            if (p.enabled && !p.isDefault) {
              menuActions.push({
                label: t("admin.disableBtn"),
                onSelect: async () => {
                  try {
                    await api.operateStorageProfile(p.id, "disable");
                    await renderAdminView(container, section);
                  } catch (err) {
                    toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
                  }
                },
              });
            }
            if (!p.isDefault) {
              menuActions.push({
                label: t("admin.makeDefaultBtn"),
                onSelect: async () => {
                  try {
                    await api.operateStorageProfile(p.id, "default");
                    toast(t("settings.savedToast"), "success");
                    await renderAdminView(container, section);
                  } catch (err) {
                    toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
                  }
                },
              });
              menuActions.push({
                label: t("common.delete"),
                danger: true,
                onSelect: async () => {
                  if (!window.confirm(t("admin.confirmDeleteStorage", { name: p.name }))) return;
                  try {
                    await api.deleteStorageProfile(p.id);
                    toast(t("admin.storageDeleted"), "success");
                    await renderAdminView(container, section);
                  } catch (err) {
                    toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
                  }
                },
              });
            }

            const statusTone = p.status === "healthy" ? "badge-success" : p.status === "error" ? "badge-danger" : "";

            const destText = storageDestination(p);

            return el(
              "tr",
              null,
              el(
                "td",
                null,
                el(
                  "div",
                  { className: "page-cell" },
                  el("strong", null, p.name),
                  el("span", { className: "cell-muted" }, providerLabel(p.provider)),
                ),
              ),
              el("td", null, el("code", { className: "dest-code", title: destText }, destText)),
              el(
                "td",
                { className: "tabular cell-muted" },
                `${t("admin.usageObjects", { count: p.objectCount ?? 0 })} · ${formatBytes(p.storedBytes ?? 0)}`,
              ),
              el(
                "td",
                null,
                el(
                  "div",
                  { className: "page-cell" },
                  el("div", null, el("span", { className: `badge ${statusTone}` }, healthStatusLabel(p.status))),
                  p.lastCheckedAt ? el("span", { className: "tabular cell-muted" }, formatDateTime(p.lastCheckedAt)) : null,
                ),
              ),
              el(
                "td",
                null,
                el(
                  "div",
                  { className: "badge-stack" },
                  p.isDefault ? el("span", { className: "badge badge-success" }, t("admin.defaultBadge")) : null,
                  el("span", { className: "badge" }, p.enabled ? t("admin.enabledBadge") : t("admin.disabledBadge")),
                ),
              ),
              el(
                "td",
                null,
                el(
                  "div",
                  { className: "cell-actions" },
                  el(
                    "button",
                    {
                      type: "button",
                      className: "btn btn-sm",
                      onClick: async () => {
                        try {
                          await api.operateStorageProfile(p.id, "test");
                          toast(t("admin.probeOk"), "success");
                          await renderAdminView(container, section);
                        } catch (err) {
                          toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
                          await renderAdminView(container, section);
                        }
                      },
                    },
                    t("admin.probeBtn"),
                  ),
                  actionMenu(menuActions),
                ),
              ),
            );
          }),
        ),
      ),
    ),
    el(
      "div",
      { className: "section-bar" },
      el("div", { className: "section-copy" }, el("h2", null, t("admin.migrationTitle")), el("p", null, t("admin.migrationDesc"))),
      el("button", { type: "button", className: "btn", onClick: openMigrationModal }, t("admin.newMigrationBtn")),
    ),
    migrations.length === 0
      ? emptyState(
          "shield",
          t("admin.migEmptyTitle"),
          t("admin.migEmptyDesc"),
          el("button", { type: "button", className: "btn", onClick: openMigrationModal }, t("admin.newMigrationBtn")),
        )
      : tableCard(
          el(
            "table",
            null,
            el(
              "thead",
              null,
              el(
                "tr",
                null,
                el("th", null, t("admin.migKindLabel")),
                el("th", null, t("admin.migTargetLabel")),
                el("th", null, t("admin.colUsage")),
                el("th", null, t("common.status")),
                el("th", null, t("pages.colUpdated")),
              ),
            ),
            el(
              "tbody",
              null,
              ...migrations.map((m) => {
                const srcName = m.sourceProfileId ? profileById.get(m.sourceProfileId) ?? "—" : "—";
                const dstName = m.targetProfileId ? profileById.get(m.targetProfileId) ?? "—" : "—";
                const stTone =
                  m.status === "completed"
                    ? "badge-success"
                    : m.status === "failed" || m.status === "completed_with_failures"
                      ? "badge-danger"
                      : "";
                return el(
                  "tr",
                  null,
                  el("td", null, el("strong", null, migrationKindLabel(m.kind))),
                  el("td", { className: "cell-muted" }, `${srcName} → ${dstName}`),
                  el(
                    "td",
                    { className: "tabular cell-muted" },
                    `${t("admin.migProgress", {
                      processed: m.processedCount,
                      migrated: m.migratedCount,
                      failed: m.failedCount,
                    })} · ${formatBytes(m.totalBytes)}`,
                  ),
                  el("td", null, el("span", { className: `badge ${stTone}` }, migrationStatusLabel(m.status))),
                  el("td", { className: "tabular cell-muted" }, formatDateTime(m.updatedAt)),
                );
              }),
            ),
          ),
        ),
  );
}
