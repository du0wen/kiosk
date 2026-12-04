import { api, formatBytes, formatDateTime, type MeResponse } from "../api.ts";
import { actionMenu, el, emptyState, icon, openModal, selectBox, tableCard, toast, type MenuAction } from "../dom.ts";
import { t } from "../i18n.ts";
import { buildQuery, navigate } from "../router.ts";

export async function renderPagesView(container: HTMLElement, query: URLSearchParams, me: MeResponse): Promise<void> {
  const q = query.get("q") || "";
  const visibility = query.get("visibility") || "";
  const sort = query.get("sort") || "updated_desc";
  const page = Number(query.get("page") || "1") || 1;

  const data = await api.listPages({ q, visibility, sort, page });
  const summary = data.summary ?? { total: data.pages.length, publicCount: 0, orgCount: 0, totalViews: 0 };

  const openPublishModal = () => {
    const titleIn = el("input", { type: "text", required: true });
    const visSel = selectBox(
      [
        { value: "org", label: t("pages.private") },
        { value: "public", label: t("pages.public") },
      ],
      "org",
      { ariaLabel: t("pages.fieldVisibility") },
    );
    const htmlIn = el("textarea", {
      rows: 9,
      placeholder: "<!doctype html>\n<html>\n  <body>\n    <h1>Hello Kiosk</h1>\n  </body>\n</html>",
      required: true,
    });
    const close = openModal(
      t("pages.publishModalTitle"),
      el(
        "form",
        {
          className: "form-stack",
          onSubmit: async (e) => {
            e.preventDefault();
            try {
              await api.publishPage(htmlIn.value, titleIn.value, visSel.getValue() as "org" | "public");
              close();
              toast(t("pages.publishedToast"), "success");
              await renderPagesView(container, query, me);
            } catch (err) {
              toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
            }
          },
        },
        el(
          "div",
          { className: "form-grid-2" },
          el("div", { className: "field" }, el("label", null, t("pages.fieldTitle")), titleIn),
          el("div", { className: "field" }, el("label", null, t("pages.fieldVisibility")), visSel.root),
        ),
        el("div", { className: "field" }, el("label", null, t("pages.fieldHtml")), htmlIn),
        el("button", { type: "submit", className: "btn btn-primary" }, t("pages.publishBtn")),
      ),
    );
  };

  const searchIn = el("input", {
    type: "text",
    className: "toolbar-search",
    value: q,
    placeholder: t("pages.searchPlaceholder"),
  });

  const applyFilters = (nextVis: string, nextSort: string) => {
    navigate(`/pages${buildQuery({ q: searchIn.value, visibility: nextVis, sort: nextSort })}`);
  };

  const visFilter = selectBox(
    [
      { value: "", label: t("pages.visAll") },
      { value: "org", label: t("pages.private") },
      { value: "public", label: t("pages.public") },
    ],
    visibility,
    {
      className: "toolbar-select",
      ariaLabel: t("pages.colVisibility"),
      onChange: (nextVis) => applyFilters(nextVis, sortFilter.getValue()),
    },
  );
  const sortFilter = selectBox(
    [
      { value: "updated_desc", label: t("pages.sortUpdatedDesc") },
      { value: "updated_asc", label: t("pages.sortUpdatedAsc") },
      { value: "views_desc", label: t("pages.sortViewsDesc") },
      { value: "title_asc", label: t("pages.sortTitleAsc") },
    ],
    sort,
    {
      className: "toolbar-select",
      ariaLabel: t("pages.colUpdated"),
      onChange: (nextSort) => applyFilters(visFilter.getValue(), nextSort),
    },
  );

  const rows = data.pages.map((p) => {
    const canManage = me.role === "owner" || me.role === "admin" || p.createdBy === me.user?.id;
    const menuItems: MenuAction[] = [
      { label: t("pages.openPreview"), href: `/v/${p.id}`, external: true },
      { label: t("pages.history"), href: `/pages/${p.id}/history` },
      { label: t("pages.exportMd"), href: `/api/v1/pages/${p.id}/export?format=md`, external: true },
      { label: t("pages.exportHtml"), href: `/api/v1/pages/${p.id}/export?format=html`, external: true },
    ];
    if (canManage) {
      menuItems.push({
        label: t("pages.rename"),
        onSelect: () => {
          const nextIn = el("input", { type: "text", value: p.title || p.id, required: true });
          const close = openModal(
            t("pages.rename"),
            el(
              "form",
              {
                className: "form-stack",
                onSubmit: async (ev) => {
                  ev.preventDefault();
                  await api.patchPage(p.id, { title: nextIn.value });
                  close();
                  await renderPagesView(container, query, me);
                },
              },
              el("div", { className: "field" }, el("label", null, t("pages.fieldTitle")), nextIn),
              el("button", { type: "submit", className: "btn btn-primary" }, t("common.save")),
            ),
          );
        },
      });
      menuItems.push({
        label: p.visibility === "public" ? t("pages.makePrivate") : t("pages.makePublic"),
        onSelect: async () => {
          try {
            await api.patchPage(p.id, { visibility: p.visibility === "public" ? "org" : "public" });
            await renderPagesView(container, query, me);
          } catch (err) {
            toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
          }
        },
      });
      menuItems.push({
        label: t("common.delete"),
        danger: true,
        onSelect: async () => {
          if (!window.confirm(t("pages.confirmDelete", { title: p.title || p.id }))) return;
          await api.deletePage(p.id);
          await renderPagesView(container, query, me);
        },
      });
    }

    return el(
      "tr",
      null,
      el(
        "td",
        null,
        el(
          "div",
          { className: "page-cell" },
          el(
            "a",
            { className: "page-link", href: `/v/${p.id}`, target: "_blank", rel: "noopener" },
            p.title || p.id,
            icon("external"),
          ),
          el("div", null, el("code", null, p.id)),
        ),
      ),
      el(
        "td",
        null,
        el(
          "span",
          { className: `badge ${p.visibility === "public" ? "badge-success" : ""}` },
          p.visibility === "public" ? t("pages.public") : t("pages.private"),
        ),
      ),
      el("td", { className: "tabular cell-muted" }, formatBytes(p.sizeBytes)),
      el("td", { className: "tabular cell-muted" }, String(p.viewCount)),
      el("td", { className: "tabular cell-muted" }, formatDateTime(p.updatedAt)),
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
              onClick: () => {
                void navigator.clipboard?.writeText(p.url);
                toast(t("common.copied"), "success");
              },
            },
            icon("copy"),
            t("common.copy"),
          ),
          actionMenu(menuItems),
        ),
      ),
    );
  });

  const publishTrigger = el(
    "button",
    { type: "button", className: "btn btn-primary", onClick: openPublishModal },
    icon("plus"),
    t("pages.publishBtn"),
  );

  container.replaceChildren(
    el(
      "div",
      { className: "page-header" },
      el("div", { className: "page-title-group" }, el("h1", null, t("pages.title")), el("p", null, t("pages.subtitle"))),
      publishTrigger,
    ),
    el(
      "div",
      { className: "stat-strip" },
      el("div", { className: "stat-card" }, el("div", { className: "stat-label" }, t("pages.total")), el("div", { className: "stat-value" }, summary.total)),
      el("div", { className: "stat-card" }, el("div", { className: "stat-label" }, t("pages.public")), el("div", { className: "stat-value" }, summary.publicCount)),
      el("div", { className: "stat-card" }, el("div", { className: "stat-label" }, t("pages.private")), el("div", { className: "stat-value" }, summary.orgCount)),
      el("div", { className: "stat-card" }, el("div", { className: "stat-label" }, t("pages.views")), el("div", { className: "stat-value" }, summary.totalViews)),
    ),
    el(
      "form",
      {
        className: "toolbar",
        onSubmit: (e) => {
          e.preventDefault();
          applyFilters(visFilter.getValue(), sortFilter.getValue());
        },
      },
      searchIn,
      visFilter.root,
      sortFilter.root,
      el("button", { type: "submit", className: "btn" }, t("common.filter")),
      el("span", { className: "toolbar-meta" }, t("pages.showingCount", { count: data.total ?? data.pages.length })),
    ),
    data.pages.length === 0
      ? emptyState(
          "pages",
          t("pages.emptyTitle"),
          t("pages.emptyDesc"),
          el("button", { type: "button", className: "btn btn-primary", onClick: openPublishModal }, icon("plus"), t("pages.publishBtn")),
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
                el("th", null, t("pages.colPage")),
                el("th", null, t("pages.colVisibility")),
                el("th", null, t("pages.colSize")),
                el("th", null, t("pages.colViews")),
                el("th", null, t("pages.colUpdated")),
                el("th", null, ""),
              ),
            ),
            el("tbody", null, ...rows),
          ),
        ),
  );
}

export async function renderPageHistoryView(container: HTMLElement, pageId: string): Promise<void> {
  const { versions } = await api.listPageVersions(pageId);
  container.replaceChildren(
    el(
      "div",
      { className: "page-header" },
      el("div", { className: "page-title-group" }, el("h1", null, `${t("pages.history")} · ${pageId}`)),
      el("a", { className: "btn", href: "/pages" }, `← ${t("common.back")}`),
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
            el("th", null, t("pages.colTime")),
            el("th", null, t("pages.colEditor")),
            el("th", null, t("pages.fieldTitle")),
            el("th", null, t("common.status")),
            el("th", null, ""),
          ),
        ),
        el(
          "tbody",
          null,
          ...versions.map((v) =>
            el(
              "tr",
              null,
              el("td", { className: "tabular" }, formatDateTime(v.createdAt)),
              el("td", { className: "cell-muted" }, v.editor || "—"),
              el("td", null, v.title || "—"),
              el("td", null, v.current ? el("span", { className: "badge badge-success" }, t("pages.currentBadge")) : ""),
              el(
                "td",
                null,
                el(
                  "div",
                  { className: "cell-actions" },
                  v.current
                    ? null
                    : el(
                        "button",
                        {
                          type: "button",
                          className: "btn btn-sm",
                          onClick: async () => {
                            await api.restorePageVersion(pageId, v.id);
                            toast(t("pages.restoredToast"), "success");
                            await renderPageHistoryView(container, pageId);
                          },
                        },
                        t("pages.restore"),
                      ),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );
}

export async function renderMembersView(container: HTMLElement, me: MeResponse): Promise<void> {
  const orgId = me.organization?.id;
  if (!orgId) return;
  const canManage = me.role === "owner" || me.role === "admin";
  const { members, invitations } = await api.listMembers(orgId);

  const inviteEmail = el("input", {
    type: "email",
    className: "inline-bar-grow",
    placeholder: t("members.emailPlaceholder"),
    required: true,
  });
  const inviteRole = selectBox(
    [
      { value: "member", label: t("members.roleMember") },
      { value: "admin", label: t("members.roleAdmin") },
    ],
    "member",
    { className: "toolbar-select", ariaLabel: t("members.colRole") },
  );

  const roleLabel = (r: string) =>
    r === "owner" ? t("members.roleOwner") : r === "admin" ? t("members.roleAdmin") : t("members.roleMember");

  const confirmMemberAction = (
    title: string,
    desc: string,
    confirmLabel: string,
    danger: boolean,
    onConfirm: () => Promise<void>,
  ) => {
    const close = openModal(
      title,
      el(
        "div",
        { className: "form-stack" },
        el("p", { className: "cell-muted" }, desc),
        el(
          "div",
          { className: "modal-actions" },
          el(
            "button",
            {
              type: "button",
              className: "btn",
              onClick: () => close(),
            },
            t("common.cancel"),
          ),
          el(
            "button",
            {
              type: "button",
              className: danger ? "btn btn-danger" : "btn btn-primary",
              onClick: async () => {
                try {
                  await onConfirm();
                  close();
                } catch (err) {
                  toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
                }
              },
            },
            confirmLabel,
          ),
        ),
      ),
    );
  };

  const nodes: Node[] = [
    el(
      "div",
      { className: "page-header" },
      el("div", { className: "page-title-group" }, el("h1", null, t("members.title")), el("p", null, t("members.subtitle"))),
    ),
  ];

  if (canManage) {
    nodes.push(
      el(
        "form",
        {
          className: "card",
          onSubmit: async (e) => {
            e.preventDefault();
            try {
              const inv = await api.inviteMember(orgId, inviteEmail.value, inviteRole.getValue());
              const url = `${window.location.origin}/invite/${inv.id}`;
              void navigator.clipboard?.writeText(url);
              toast(t("members.invitedToast", { url }), "success");
              await renderMembersView(container, me);
            } catch (err) {
              toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
            }
          },
        },
        el(
          "div",
          { className: "inline-bar" },
          inviteEmail,
          inviteRole.root,
          el("button", { type: "submit", className: "btn btn-primary" }, t("members.inviteBtn")),
        ),
      ),
    );
  }

  nodes.push(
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
            el("th", null, t("members.colMember")),
            el("th", null, t("members.colRole")),
            el("th", null, t("common.status")),
            el("th", null, t("members.colJoined")),
            el("th", null, ""),
          ),
        ),
        el(
          "tbody",
          null,
          ...members.map((m) => {
            const isDisabled = m.status === "disabled";
            const memberLabel = m.name ? `${m.name} (${m.email})` : m.email;
            const actions: MenuAction[] = [];
            if (canManage && m.role !== "owner" && m.userId !== me.user?.id) {
              actions.push({
                label: m.role === "admin" ? t("members.setMember") : t("members.setAdmin"),
                onSelect: async () => {
                  try {
                    await api.updateMember(orgId, m.id, { role: m.role === "admin" ? "member" : "admin" });
                    toast(t("members.roleUpdatedToast"), "success");
                    await renderMembersView(container, me);
                  } catch (err) {
                    toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
                  }
                },
              });
              if (isDisabled) {
                actions.push({
                  label: t("members.enable"),
                  onSelect: async () => {
                    try {
                      await api.updateMember(orgId, m.id, { disabled: false });
                      toast(t("members.enabledToast"), "success");
                      await renderMembersView(container, me);
                    } catch (err) {
                      toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
                    }
                  },
                });
              } else {
                actions.push({
                  label: t("members.disable"),
                  danger: true,
                  onSelect: () =>
                    confirmMemberAction(
                      t("members.disableConfirmTitle"),
                      t("members.disableConfirmDesc", { member: memberLabel }),
                      t("members.disable"),
                      true,
                      async () => {
                        await api.updateMember(orgId, m.id, { disabled: true });
                        toast(t("members.disabledToast"), "success");
                        await renderMembersView(container, me);
                      },
                    ),
                });
              }
              actions.push({
                label: t("members.remove"),
                danger: true,
                onSelect: () =>
                  confirmMemberAction(
                    t("members.removeConfirmTitle"),
                    t("members.removeConfirmDesc", { member: memberLabel }),
                    t("members.remove"),
                    true,
                    async () => {
                      await api.removeMember(orgId, m.id);
                      toast(t("members.removedToast"), "success");
                      await renderMembersView(container, me);
                    },
                  ),
              });
            }
            return el(
              "tr",
              null,
              el("td", null, el("div", { className: "page-cell" }, el("strong", null, m.name || m.email), el("span", { className: "cell-muted" }, m.email))),
              el("td", null, el("span", { className: "badge" }, roleLabel(m.role))),
              el(
                "td",
                null,
                isDisabled
                  ? el("span", { className: "badge badge-warn" }, t("members.statusDisabled"))
                  : el("span", { className: "badge badge-success" }, t("members.statusActive")),
              ),
              el("td", { className: "tabular cell-muted" }, formatDateTime(m.joinedAt)),
              el("td", null, actions.length > 0 ? el("div", { className: "cell-actions" }, actionMenu(actions)) : null),
            );
          }),
        ),
      ),
    ),
  );

  if (invitations.length > 0) {
    nodes.push(
      el(
        "div",
        { className: "card" },
        el("div", { className: "card-title" }, t("members.pendingTitle")),
        el(
          "div",
          null,
          ...invitations.map((inv) =>
            el(
              "div",
              { className: "pending-row" },
              el("span", null, `${inv.email} · ${roleLabel(inv.role)} `, el("code", null, `/invite/${inv.id}`)),
              canManage
                ? el(
                    "button",
                    {
                      type: "button",
                      className: "btn btn-sm",
                      onClick: async () => {
                        try {
                          await api.cancelInvitation(orgId, inv.id);
                          await renderMembersView(container, me);
                        } catch (err) {
                          toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
                        }
                      },
                    },
                    t("members.cancelInvite"),
                  )
                : null,
            ),
          ),
        ),
      ),
    );
  }

  container.replaceChildren(...nodes);
}
