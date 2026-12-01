import { api, ApiClientError, type MeResponse, type OrganizationSummary } from "./api.ts";
import { el, icon, languageSelect, openModal, selectBox, toast } from "./dom.ts";
import { getLocale, onLocaleChange, setLocale, t } from "./i18n.ts";
import { matchRoute, navigate, onRouteChange } from "./router.ts";
import { confirmSignOut, renderAuthorizeView, renderAuthView, renderInviteView, renderReportView, renderSetupView } from "./views/standalone.ts";
import { renderMembersView, renderPageHistoryView, renderPagesView } from "./views/pages.ts";
import { renderAdminView, renderSettingsView } from "./views/settings_admin.ts";

let cachedMe: MeResponse | null = null;
let cachedOrgs: OrganizationSummary[] = [];
let sidebarCollapsed =
  typeof localStorage !== "undefined" && localStorage.getItem("kiosk_sidebar_collapsed") === "1";

function setSidebarCollapsed(next: boolean): void {
  sidebarCollapsed = next;
  if (typeof localStorage !== "undefined") {
    localStorage.setItem("kiosk_sidebar_collapsed", next ? "1" : "0");
  }
}

async function loadSession(): Promise<"ok" | "unauth" | "setup"> {
  try {
    cachedMe = await api.getMe();
    const { organizations } = await api.listOrgs();
    cachedOrgs = organizations;
    return "ok";
  } catch (err) {
    cachedMe = null;
    if (err instanceof ApiClientError && err.code === "setup_required") {
      return "setup";
    }
    return "unauth";
  }
}

async function renderApp(): Promise<void> {
  const appRoot = document.getElementById("app");
  if (!appRoot) return;

  const route = matchRoute(window.location.pathname, window.location.search);

  if (route.name === "report") {
    renderReportView(appRoot, route.query);
    return;
  }
  if (route.name === "setup") {
    await renderSetupView(appRoot, async () => {
      await loadSession();
    });
    return;
  }
  if (route.name === "invite") {
    await renderInviteView(appRoot, route.params.invitationId, async () => {
      await loadSession();
    });
    return;
  }

  const state = cachedMe ? "ok" : await loadSession();
  if (state === "setup") {
    navigate("/setup", true);
    return;
  }

  if (route.name === "sign-in") {
    if (state === "ok") {
      const cb = route.query.get("callback");
      if (cb && cb.startsWith("/")) {
        if (cb.startsWith("/api/") || cb.startsWith("/oauth/mcp/authorize?") || cb.startsWith("/serve-auth") || cb.startsWith("/v/")) {
          window.location.assign(cb);
        } else {
          navigate(cb, true);
        }
        return;
      }
      navigate("/pages", true);
      return;
    }
    await renderAuthView(appRoot, route.query, async () => {
      await loadSession();
    });
    return;
  }

  if (state === "unauth" || !cachedMe) {
    const cb = `${window.location.pathname}${window.location.search}`;
    navigate(`/sign-in?callback=${encodeURIComponent(cb)}`, true);
    return;
  }

  const signOut = async () => {
    await api.signOut();
    cachedMe = null;
    cachedOrgs = [];
  };

  if (route.name === "authorize") {
    renderAuthorizeView(appRoot, route.query, cachedMe, cachedOrgs, signOut);
    return;
  }

  const me = cachedMe;
  const isNarrow = route.name === "settings";
  const shell = el("div", { className: `shell ${sidebarCollapsed ? "is-sidebar-collapsed" : ""}` });

  const closeMobileDrawer = () => {
    shell.classList.remove("is-drawer-open");
  };
  const openMobileDrawer = () => {
    shell.classList.add("is-drawer-open");
  };
  const toggleDesktopSidebar = () => {
    const next = !shell.classList.contains("is-sidebar-collapsed");
    shell.classList.toggle("is-sidebar-collapsed", next);
    setSidebarCollapsed(next);
  };

  const activeOrgId = cachedOrgs.find((o) => o.isActive)?.id ?? me.organization?.id ?? "";
  const orgSelect = selectBox(
    [
      ...cachedOrgs.map((o) => ({ value: o.id, label: o.name })),
      {
        value: "__new__",
        label: t("nav.newOrg"),
        dividerBefore: true,
        iconName: "plus" as const,
        isAction: true,
      },
    ],
    activeOrgId,
    {
      ariaLabel: t("nav.workspaceLabel"),
      onChange: async (nextId) => {
        closeMobileDrawer();
        if (nextId === "__new__") {
          const nameIn = el("input", { type: "text", required: true });
          const close = openModal(
            t("nav.newOrg"),
            el(
              "form",
              {
                className: "form-stack",
                onSubmit: async (ev) => {
                  ev.preventDefault();
                  await api.createOrg(nameIn.value);
                  close();
                  await loadSession();
                  await renderApp();
                },
              },
              el("div", { className: "field" }, el("label", null, t("settings.workspaceName")), nameIn),
              el("button", { type: "submit", className: "btn btn-primary" }, t("common.confirm")),
            ),
          );
          return;
        }
        await api.setActiveOrg(nextId);
        await loadSession();
        await renderApp();
      },
    },
  );

  const sidebar = el(
    "aside",
    { className: "sidebar" },
    el(
      "div",
      { className: "brand-row" },
      el("span", { className: "brand-mark" }, el("span", { className: "brand-dot" }), "Kiosk"),
      el(
        "div",
        { className: "brand-actions" },
        el("div", { className: "desktop-only" }, languageSelect("sm", "right")),
        el(
          "button",
          {
            type: "button",
            className: "btn btn-ghost btn-sm btn-icon desktop-only",
            title: t("nav.toggleMenu"),
            ariaLabel: t("nav.toggleMenu"),
            onClick: toggleDesktopSidebar,
          },
          icon("sidebar"),
        ),
        el(
          "button",
          {
            type: "button",
            className: "btn btn-ghost btn-sm btn-icon mobile-only",
            title: t("common.close"),
            ariaLabel: t("common.close"),
            onClick: closeMobileDrawer,
          },
          icon("close"),
        ),
      ),
    ),
    el(
      "div",
      { className: "workspace-box" },
      el("span", { className: "workspace-label" }, t("nav.workspaceLabel")),
      orgSelect.root,
    ),
    el(
      "nav",
      { className: "nav-list" },
      el(
        "a",
        {
          className: `nav-link ${route.name === "pages" || route.name === "page-history" ? "active" : ""}`,
          href: "/pages",
          onClick: closeMobileDrawer,
        },
        icon("pages"),
        t("nav.pages"),
      ),
      el(
        "a",
        {
          className: `nav-link ${route.name === "members" ? "active" : ""}`,
          href: "/members",
          onClick: closeMobileDrawer,
        },
        icon("users"),
        t("nav.members"),
      ),
      el(
        "a",
        {
          className: `nav-link ${route.name === "settings" ? "active" : ""}`,
          href: "/settings/general",
          onClick: closeMobileDrawer,
        },
        icon("settings"),
        t("nav.settings"),
      ),
      me.isSystemAdmin
        ? el(
            "a",
            {
              className: `nav-link ${route.name === "admin" ? "active" : ""}`,
              href: "/admin/overview",
              onClick: closeMobileDrawer,
            },
            icon("shield"),
            t("nav.admin"),
          )
        : null,
    ),
    el(
      "div",
      { className: "sidebar-footer" },
      el("span", { className: "sidebar-email", title: me.user?.email || "" }, me.user?.email || ""),
      el(
        "button",
        {
          type: "button",
          className: "btn btn-ghost btn-sm btn-icon",
          title: t("nav.signOut"),
          onClick: () => confirmSignOut(signOut, () => navigate("/sign-in", true)),
        },
        icon("logout"),
      ),
    ),
  );

  const backdrop = el("div", {
    className: "sidebar-backdrop",
    onClick: closeMobileDrawer,
  });

  const mobileTopbar = el(
    "header",
    { className: "mobile-topbar" },
    el(
      "div",
      { className: "mobile-topbar-left" },
      el(
        "button",
        {
          type: "button",
          className: "btn btn-ghost btn-sm btn-icon",
          title: t("nav.toggleMenu"),
          ariaLabel: t("nav.toggleMenu"),
          onClick: openMobileDrawer,
        },
        icon("menu"),
      ),
      el("span", { className: "brand-mark" }, el("span", { className: "brand-dot" }), "Kiosk"),
    ),
    languageSelect("sm", "right"),
  );

  const desktopExpandBtn = el(
    "button",
    {
      type: "button",
      className: "btn btn-ghost btn-sm btn-icon sidebar-expand-floating desktop-only",
      title: t("nav.toggleMenu"),
      ariaLabel: t("nav.toggleMenu"),
      onClick: toggleDesktopSidebar,
    },
    icon("sidebar"),
  );

  const stage = el("div", { className: `stage ${isNarrow ? "stage-narrow" : ""}` });
  const mainWrap = el("main", { className: "main-wrap" }, stage);
  const mainColumn = el("div", { className: "main-column" }, mobileTopbar, desktopExpandBtn, mainWrap);

  shell.append(sidebar, backdrop, mainColumn);
  appRoot.replaceChildren(shell);

  try {
    if (route.name === "page-history") {
      await renderPageHistoryView(stage, route.params.id);
    } else if (route.name === "members") {
      await renderMembersView(stage, me);
    } else if (route.name === "settings") {
      await renderSettingsView(stage, route.params.tab, me, async () => {
        await loadSession();
      });
    } else if (route.name === "admin") {
      await renderAdminView(stage, route.params.section);
    } else {
      await renderPagesView(stage, route.query, me);
    }
  } catch (err) {
    toast(err instanceof Error ? err.message : t("common.empty"), "error");
  }
}

if (typeof document !== "undefined") {
  document.addEventListener("keydown", (ev) => {
    if (ev.key === "Escape" && !document.querySelector("dialog.modal[open]")) {
      document.querySelector(".shell.is-drawer-open")?.classList.remove("is-drawer-open");
    }
  });
}

setLocale(getLocale(), false);
onLocaleChange(() => {
  void renderApp();
});
onRouteChange(() => {
  void renderApp();
});
void renderApp();
