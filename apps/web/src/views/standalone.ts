import { api, ApiClientError, type MeResponse, type OrganizationSummary } from "../api.ts";
import { el, finishAnimations, icon, languageSelect, openModal, selectBox, toast, type IconName } from "../dom.ts";
import { t } from "../i18n.ts";
import { navigate } from "../router.ts";

function finishPostAuthRedirect(callback: string): void {
  const target = callback && callback.startsWith("/") ? callback : "/pages";
  if (target.startsWith("/api/") || target.startsWith("/oauth/mcp/authorize?") || target.startsWith("/serve-auth") || target.startsWith("/v/")) {
    window.location.assign(target);
    return;
  }
  navigate(target, true);
}

function standaloneTopbar(): HTMLElement {
  return el(
    "div",
    { className: "standalone-topbar" },
    el("div", { className: "brand-mark" }, el("span", { className: "brand-dot" }), "Kiosk"),
    languageSelect("sm", "right"),
  );
}

function passwordInput(isNew: boolean): HTMLInputElement {
  const input = el("input", { type: "password", name: "password", required: true });
  input.autocomplete = isNew ? "new-password" : "current-password";
  if (isNew) input.pattern = ".{8,}";
  return input;
}

export function confirmSignOut(onSignOut: () => Promise<void>, onComplete: () => void): void {
  const error = el("p", { className: "auth-error", role: "alert" });
  let pending = false;
  const cancel = el("button", {
    type: "button", className: "btn btn-secondary", onClick: () => void close(),
  }, t("common.cancel"));
  cancel.autofocus = true;
  const confirm = el("button", {
    type: "button",
    className: "btn btn-primary",
    onClick: async () => {
      if (pending) return;
      pending = true;
      cancel.disabled = true;
      confirm.disabled = true;
      confirm.setAttribute("aria-busy", "true");
      confirm.textContent = t("auth.signingOut");
      error.textContent = "";
      try {
        await onSignOut();
      } catch {
        error.textContent = t("auth.signOutFailed");
        pending = false;
        cancel.disabled = false;
        confirm.disabled = false;
        confirm.removeAttribute("aria-busy");
        confirm.textContent = t("nav.signOut");
        confirm.focus();
        return;
      }
      await close();
      onComplete();
    },
  }, t("nav.signOut"));
  const content = el("div", { className: "form-stack" },
    el("p", null, t("auth.signOutPrompt")),
    error,
    el("div", { className: "inline-bar auth-dialog-actions" }, cancel, confirm),
  );
  const close = openModal(t("nav.signOut"), content, {
    animated: true,
    canDismiss: () => !pending,
  });
}

export async function renderAuthView(
  container: HTMLElement,
  query: URLSearchParams,
  onSignedIn: () => Promise<void>,
): Promise<void> {
  let isSignUp = false;
  const callback = query.get("callback") || "/pages";
  const providers = await api.getAuthProviders().catch(() => ({
    emailPassword: true,
    github: false,
    google: false,
    oidc: false,
    oidcDisplayName: null,
    allowPublicSignup: true,
  }));

  const draw = () => {
    container.replaceChildren();
    const nameInput = el("input", { type: "text", name: "name", required: true });
    const emailInput = el("input", { type: "email", name: "email", required: true });
    const pwInput = passwordInput(isSignUp);
    const submitLabel = t(isSignUp ? "auth.signUpBtn" : "auth.signInBtn");
    const submit = el("button", { type: "submit", className: "btn btn-primary" }, submitLabel);

    const form = el(
      "form",
      {
        className: "form-stack",
        onSubmit: async (e) => {
          e.preventDefault();
          if (submit.disabled) return;
          submit.disabled = true;
          submit.setAttribute("aria-busy", "true");
          submit.textContent = t(isSignUp ? "auth.signingUp" : "auth.signingIn");
          try {
            if (isSignUp) {
              await api.signUp(nameInput.value, emailInput.value, pwInput.value);
            } else {
              await api.signIn(emailInput.value, pwInput.value);
            }
            await onSignedIn();
            card.classList.add("is-closing");
            await finishAnimations(card);
            finishPostAuthRedirect(callback);
          } catch (err) {
            toast(err instanceof ApiClientError ? err.message : t("auth.failed"), "error");
            card.classList.remove("is-closing");
            submit.disabled = false;
            submit.removeAttribute("aria-busy");
            submit.textContent = submitLabel;
          }
        },
      },
      isSignUp ? el("div", { className: "field" }, el("label", null, t("auth.name")), nameInput) : null,
      el("div", { className: "field" }, el("label", null, t("auth.email")), emailInput),
      el("div", { className: "field" }, el("label", null, t(isSignUp ? "auth.newPassword" : "auth.password")), pwInput),
      submit,
    );

    const oauthButtons: HTMLElement[] = [];
    const cbParam = encodeURIComponent(callback);
    if (providers.github) {
      oauthButtons.push(el("a", { className: "btn", href: `/api/auth/oauth/github/start?callbackURL=${cbParam}`, target: "_self" }, "GitHub"));
    }
    if (providers.google) {
      oauthButtons.push(el("a", { className: "btn", href: `/api/auth/oauth/google/start?callbackURL=${cbParam}`, target: "_self" }, "Google"));
    }
    if (providers.oidc) {
      oauthButtons.push(
        el("a", { className: "btn", href: `/api/auth/oauth/oidc/start?callbackURL=${cbParam}`, target: "_self" }, providers.oidcDisplayName || "SSO"),
      );
    }
    for (const a of oauthButtons) {
      a.addEventListener("click", (ev) => ev.stopPropagation());
    }

    const card = el(
      "section",
      { className: "standalone-card auth-card" },
      standaloneTopbar(),
      el(
        "div",
        { className: "standalone-head" },
        el("h1", null, t(isSignUp ? "auth.signUpTitle" : "auth.signInTitle")),
        el("p", null, t("auth.tagline")),
      ),
      form,
      oauthButtons.length > 0 ? el("div", { className: "divider-label" }, t("auth.orContinueWith")) : null,
      oauthButtons.length > 0 ? el("div", { className: "inline-bar" }, ...oauthButtons) : null,
      providers.allowPublicSignup
        ? el(
            "button",
            {
              type: "button",
              className: "btn btn-ghost btn-sm",
              onClick: () => {
                if (submit.disabled) return;
                isSignUp = !isSignUp;
                draw();
              },
            },
            t(isSignUp ? "auth.switchSignIn" : "auth.switchSignUp"),
          )
        : null,
    );
    container.appendChild(el("main", { className: "center-canvas" }, card));
  };

  draw();
}

export async function renderSetupView(container: HTMLElement, onCompleted: () => Promise<void>): Promise<void> {
  container.replaceChildren(el("main", { className: "center-canvas" }, el("p", null, t("common.loading"))));
  let status;
  try {
    status = await api.getSetupStatus();
  } catch {
    navigate("/pages", true);
    return;
  }

  const appOriginIn = el("input", { type: "url", value: status.defaults.appOrigin, required: true });
  const serveOriginIn = el("input", { type: "url", value: status.defaults.serveOrigin, required: true });
  const dbUrlIn = el("input", {
    type: "text",
    value: status.defaults.databaseUrl,
    placeholder: "postgresql://kiosk:secret@localhost:5432/kiosk?sslmode=disable",
    required: true,
  });
  const storageDirIn = el("input", { type: "text", value: status.defaults.localStorageDir });
  const setupS3RegionIn = el("input", { type: "text", value: "auto" });
  const setupS3BucketIn = el("input", { type: "text" });
  const setupS3EndpointIn = el("input", { type: "url", placeholder: t("admin.s3EndpointPlaceholder") });
  const setupS3AccessIn = el("input", { type: "text" });
  const setupS3SecretIn = el("input", { type: "password" });
  const setupBlobTokenIn = el("input", { type: "password" });
  const setupStorageFields = el("div", { className: "form-stack" });

  const drawSetupStorage = (prov: string) => {
    storageDirIn.required = prov === "filesystem";
    setupS3BucketIn.required = prov === "s3";
    setupS3AccessIn.required = prov === "s3";
    setupS3SecretIn.required = prov === "s3";
    setupBlobTokenIn.required = prov === "vercel_blob";
    if (prov === "s3") {
      setupStorageFields.replaceChildren(
        el(
          "div",
          { className: "form-grid-2" },
          el("div", { className: "field" }, el("label", null, t("admin.s3Region")), setupS3RegionIn),
          el("div", { className: "field" }, el("label", null, t("admin.s3Bucket")), setupS3BucketIn),
        ),
        el("div", { className: "field" }, el("label", null, t("admin.s3Endpoint")), setupS3EndpointIn),
        el(
          "div",
          { className: "form-grid-2" },
          el("div", { className: "field" }, el("label", null, t("admin.s3AccessKey")), setupS3AccessIn),
          el("div", { className: "field" }, el("label", null, t("admin.s3SecretKey")), setupS3SecretIn),
        ),
      );
    } else if (prov === "vercel_blob") {
      setupStorageFields.replaceChildren(
        el("div", { className: "field" }, el("label", null, t("admin.blobToken")), setupBlobTokenIn),
      );
    } else {
      setupStorageFields.replaceChildren(
        el("div", { className: "field" }, el("label", null, t("setup.storageDir")), storageDirIn),
      );
    }
  };

  const setupProviderSel = selectBox(
    [
      { value: "filesystem", label: t("admin.providerFilesystem") },
      { value: "s3", label: t("admin.providerS3") },
      { value: "vercel_blob", label: t("admin.providerVercel") },
    ],
    "filesystem",
    { ariaLabel: t("admin.colProvider"), onChange: (next) => drawSetupStorage(next) },
  );
  drawSetupStorage("filesystem");

  const buildSetupStoragePayload = () => {
    const prov = setupProviderSel.getValue();
    if (prov === "s3") {
      return {
        provider: "s3",
        config: {
          region: setupS3RegionIn.value.trim() || "auto",
          bucket: setupS3BucketIn.value.trim(),
          endpoint: setupS3EndpointIn.value.trim(),
        },
        credentials: {
          accessKeyId: setupS3AccessIn.value.trim(),
          secretAccessKey: setupS3SecretIn.value.trim(),
        },
      };
    }
    if (prov === "vercel_blob") {
      return {
        provider: "vercel_blob",
        config: {},
        credentials: { token: setupBlobTokenIn.value.trim() },
      };
    }
    return {
      provider: "filesystem",
      localDir: storageDirIn.value.trim(),
      config: { rootPath: storageDirIn.value.trim() },
      credentials: {},
    };
  };

  const adminNameIn = el("input", { type: "text", required: true });
  const adminEmailIn = el("input", { type: "email", required: true });
  const adminPwIn = passwordInput(true);
  const wsNameIn = el("input", { type: "text" });
  const snippetBox = el("div", { className: "form-stack" });

  const form = el(
    "form",
    {
      className: "form-stack",
      onSubmit: async (e) => {
        e.preventDefault();
        try {
          const res = await api.completeSetup({
            appOrigin: appOriginIn.value,
            serveOrigin: serveOriginIn.value,
            databaseUrl: dbUrlIn.value,
            allowPublicSignup: false,
            storage: buildSetupStoragePayload(),
            admin: {
              name: adminNameIn.value,
              email: adminEmailIn.value,
              password: adminPwIn.value,
              workspaceName: wsNameIn.value,
            },
          });
          if (res.envSnippet) {
            snippetBox.replaceChildren(
              el("textarea", { rows: 6, value: res.envSnippet }),
              el("button", { type: "button", className: "btn btn-primary", onClick: () => navigate("/pages", true) }, t("auth.signInBtn")),
            );
            return;
          }
          await onCompleted();
          navigate("/pages", true);
        } catch (err) {
          toast(err instanceof Error ? err.message : t("common.empty"), "error");
        }
      },
    },
    el(
      "div",
      { className: "form-grid-2" },
      el("div", { className: "field" }, el("label", null, t("setup.appOrigin")), appOriginIn),
      el("div", { className: "field" }, el("label", null, t("setup.serveOrigin")), serveOriginIn),
    ),
    el(
      "div",
      { className: "field" },
      el("label", null, t("setup.dbUrl")),
      dbUrlIn,
      el(
        "div",
        { className: "inline-bar" },
        el(
          "button",
          {
            type: "button",
            className: "btn btn-sm",
            onClick: async () => {
              try {
                await api.testSetupDb(dbUrlIn.value);
                toast(t("setup.dbOk"), "success");
              } catch (err) {
                toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
              }
            },
          },
          t("setup.testDb"),
        ),
        el(
          "button",
          {
            type: "button",
            className: "btn btn-sm",
            onClick: async () => {
              try {
                await api.initSetupDb(dbUrlIn.value);
                toast(t("setup.migratedOk"), "success");
              } catch (err) {
                toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
              }
            },
          },
          t("setup.initDb"),
        ),
      ),
    ),
    el("div", { className: "field" }, el("label", null, t("admin.colProvider")), setupProviderSel.root),
    setupStorageFields,
    el(
      "div",
      { className: "inline-bar" },
      el(
        "button",
        {
          type: "button",
          className: "btn btn-sm",
          onClick: async () => {
            try {
              const p = buildSetupStoragePayload();
              await api.testSetupStorage({ provider: p.provider, config: p.config, credentials: p.credentials });
              toast(t("setup.storageOk"), "success");
            } catch (err) {
              toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
            }
          },
        },
        t("setup.testStorage"),
      ),
    ),
    el(
      "div",
      { className: "form-grid-2" },
      el("div", { className: "field" }, el("label", null, t("auth.name")), adminNameIn),
      el("div", { className: "field" }, el("label", null, t("settings.workspaceName")), wsNameIn),
    ),
    el("div", { className: "field" }, el("label", null, t("auth.email")), adminEmailIn),
    el("div", { className: "field" }, el("label", null, t("auth.newPassword")), adminPwIn),
    el("button", { type: "submit", className: "btn btn-primary" }, t("setup.completeBtn")),
    snippetBox,
  );

  const card = el(
    "section",
    { className: "standalone-card standalone-card-wide" },
    standaloneTopbar(),
    el("div", { className: "standalone-head" }, el("h1", null, t("setup.title")), el("p", null, t("setup.subtitle"))),
    form,
  );
  container.replaceChildren(el("main", { className: "center-canvas" }, card));
}

export async function renderInviteView(container: HTMLElement, invitationId: string, onAccepted: () => Promise<void>): Promise<void> {
  try {
    const inv = await api.getInvitation(invitationId);
    const roleLabel = inv.role === "admin" ? t("members.roleAdmin") : t("members.roleMember");
    const card = el(
      "section",
      { className: "standalone-card" },
      standaloneTopbar(),
      el(
        "div",
        { className: "standalone-head" },
        el("h1", null, t("invite.joinTitle", { org: inv.organizationName })),
        el("p", null, t("invite.joinDesc", { email: inv.email, role: roleLabel })),
      ),
      el(
        "div",
        { className: "inline-bar" },
        el(
          "button",
          {
            type: "button",
            className: "btn btn-primary",
            onClick: async () => {
              try {
                await api.acceptInvitation(invitationId);
                await onAccepted();
                navigate("/pages", true);
              } catch (err) {
                if (err instanceof ApiClientError && err.status === 401) {
                  navigate(`/sign-in?callback=${encodeURIComponent(`/invite/${invitationId}`)}`);
                  return;
                }
                toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
              }
            },
          },
          t("invite.acceptBtn"),
        ),
        el(
          "button",
          {
            type: "button",
            className: "btn",
            onClick: async () => {
              await api.rejectInvitation(invitationId).catch(() => null);
              navigate("/pages");
            },
          },
          t("invite.declineBtn"),
        ),
      ),
    );
    container.replaceChildren(el("main", { className: "center-canvas" }, card));
  } catch {
    container.replaceChildren(
      el(
        "main",
        { className: "center-canvas" },
        el("section", { className: "standalone-card" }, standaloneTopbar(), el("h1", null, t("common.empty"))),
      ),
    );
  }
}

export function renderReportView(container: HTMLElement, query: URLSearchParams): void {
  const defaultUrl = query.get("url") || (query.get("id") ? `/p/${query.get("id")}` : "");
  const urlIn = el("input", { type: "text", value: defaultUrl, required: true });
  const catSel = selectBox(
    [
      { value: "phishing", label: t("report.catPhishing") },
      { value: "malware", label: t("report.catMalware") },
      { value: "copyright", label: t("report.catCopyright") },
      { value: "other", label: t("report.catOther") },
    ],
    "phishing",
    { ariaLabel: t("report.category") },
  );
  const reasonIn = el("textarea", { rows: 4, required: true });

  const card = el(
    "section",
    { className: "standalone-card" },
    standaloneTopbar(),
    el("div", { className: "standalone-head" }, el("h1", null, t("report.title")), el("p", null, t("report.subtitle"))),
    el(
      "form",
      {
        className: "form-stack",
        onSubmit: async (e) => {
          e.preventDefault();
          try {
            await api.submitReport(urlIn.value, reasonIn.value, catSel.getValue());
            card.replaceChildren(
              standaloneTopbar(),
              el("div", { className: "standalone-head" }, el("h1", null, t("report.title")), el("p", null, t("report.thanks"))),
            );
          } catch (err) {
            toast(err instanceof Error ? err.message : t("admin.statusError"), "error");
          }
        },
      },
      el("div", { className: "field" }, el("label", null, t("report.pageUrl")), urlIn),
      el("div", { className: "field" }, el("label", null, t("report.category")), catSel.root),
      el("div", { className: "field" }, el("label", null, t("report.details")), reasonIn),
      el("button", { type: "submit", className: "btn btn-primary" }, t("report.submitBtn")),
    ),
  );
  container.replaceChildren(el("main", { className: "center-canvas" }, card));
}

function orgRoleLabel(role: string): string {
  if (role === "owner") return t("members.roleOwner");
  if (role === "admin") return t("members.roleAdmin");
  return t("members.roleMember");
}

function formatClientDisplayName(clientId: string): string {
  if (clientId === "kiosk-cli") return "Kiosk CLI";
  return clientId;
}

export function renderAuthorizeView(
  container: HTMLElement,
  query: URLSearchParams,
  me: MeResponse,
  orgs: OrganizationSummary[],
  onSwitchAccount: () => Promise<void>,
): void {
  const clientId = (query.get("client_id") || "").trim();
  const redirectUri = (query.get("redirect_uri") || "").trim();
  const state = query.get("state") || "";
  const codeChallenge = (query.get("code_challenge") || "").trim();
  const codeChallengeMethod = (query.get("code_challenge_method") || "").trim();
  const scope = (query.get("scope") || "openid").trim();
  const resource = query.get("resource") ?? undefined;

  const isValidRequest =
    clientId !== "" &&
    redirectUri !== "" &&
    codeChallenge !== "" &&
    codeChallengeMethod === "S256";

  if (!isValidRequest) {
    const invalidCard = el(
      "section",
      { className: "standalone-card standalone-card-consent" },
      standaloneTopbar(),
      el(
        "div",
        { className: "standalone-head" },
        el("h1", null, t("authorize.invalidTitle")),
        el("p", null, t("authorize.invalidDesc")),
      ),
      el("a", { className: "btn", href: "/pages" }, t("common.back")),
    );
    container.replaceChildren(el("main", { className: "center-canvas" }, invalidCard));
    return;
  }

  let clientName = formatClientDisplayName(clientId);
  if (resource) {
    try {
      clientName = new URL(redirectUri).hostname;
    } catch {
      clientName = redirectUri;
    }
  }
  const defaultOrgId = orgs.find((o) => o.isActive)?.id ?? me.organization?.id ?? orgs[0]?.id ?? "";
  let selectedOrgId = defaultOrgId;
  let busy = false;

  const orgSelect = selectBox(
    orgs.map((o) => ({
      value: o.id,
      label: `${o.name} · ${orgRoleLabel(o.role)}`,
    })),
    defaultOrgId,
    {
      ariaLabel: t("authorize.workspaceLabel"),
      onChange: (next) => {
        selectedOrgId = next;
      },
    },
  );

  const requestedScopes = scope.split(/\s+/);
  const permissions: Array<{ iconName: IconName; title: string; desc: string; scope: string }> = [
    {
      iconName: "user",
      title: t("authorize.scopeIdentityTitle"),
      desc: t("authorize.scopeIdentityDesc"),
      scope: "identity:read",
    },
    {
      iconName: "pages",
      title: t("authorize.scopeReadTitle"),
      desc: t("authorize.scopeReadDesc"),
      scope: "pages:read",
    },
    {
      iconName: "edit",
      title: t("authorize.scopeWriteTitle"),
      desc: t("authorize.scopeWriteDesc"),
      scope: "pages:write",
    },
    {
      iconName: "download",
      title: t("authorize.scopeExportTitle"),
      desc: t("authorize.scopeExportDesc"),
      scope: "pages:export",
    },
  ];

  const approveLabel = t(resource ? "authorize.mcpApproveBtn" : "authorize.approveBtn");
  const approveBtn = el(
    "button",
    {
      type: "button",
      className: "btn btn-primary",
      disabled: orgs.length === 0,
      onClick: () => void submitDecision("approve"),
    },
    approveLabel,
  );

  const denyBtn = el(
    "button",
    {
      type: "button",
      className: "btn",
      onClick: () => void submitDecision("deny"),
    },
    t("authorize.denyBtn"),
  );

  async function submitDecision(decision: "approve" | "deny"): Promise<void> {
    if (busy) return;
    if (decision === "approve" && !selectedOrgId) {
      toast(t("authorize.noOrgs"), "error");
      return;
    }
    busy = true;
    approveBtn.disabled = true;
    denyBtn.disabled = true;
    if (decision === "approve") {
      approveBtn.textContent = t("authorize.approvingBtn");
    }
    try {
      const res = await api.authorizeOidcClient({
        clientId,
        redirectUri,
        state,
        codeChallenge,
        codeChallengeMethod,
        scope,
        resource,
        organizationId: decision === "approve" ? selectedOrgId : undefined,
        decision,
      });
      window.location.assign(res.redirectUrl);
    } catch (err) {
      busy = false;
      approveBtn.disabled = orgs.length === 0;
      denyBtn.disabled = false;
      approveBtn.textContent = approveLabel;
      toast(err instanceof ApiClientError ? err.message : t("authorize.failed"), "error");
    }
  }

  const card = el(
    "section",
    { className: "standalone-card standalone-card-consent" },
    standaloneTopbar(),
    el(
      "div",
      { className: "consent-hero" },
      el(
        "div",
        { className: "consent-pair", ariaLabel: clientName },
        el("span", { className: "consent-app-tile" }, icon("terminal")),
        el("span", { className: "consent-connector" }),
        el("span", { className: "consent-app-tile consent-app-tile-kiosk" }, el("span", { className: "brand-dot" })),
      ),
      el("h1", null, t(resource ? "authorize.mcpTitle" : "authorize.title")),
      el("p", null, t(resource ? "authorize.mcpSubtitle" : "authorize.subtitle", { client: clientName })),
    ),
    el(
      "div",
      { className: "consent-account" },
      el(
        "div",
        { className: "consent-account-info" },
        el("span", { className: "consent-account-label" }, t("authorize.signedInAs")),
        el(
          "span",
          { className: "consent-account-user" },
          me.user?.name ? `${me.user.name} (${me.user.email})` : me.user?.email || "",
        ),
      ),
      el(
        "button",
        {
          type: "button",
          className: "btn btn-ghost btn-sm",
          onClick: () => {
            const cb = `${window.location.pathname}${window.location.search}`;
            confirmSignOut(onSwitchAccount, () => {
              navigate(`/sign-in?callback=${encodeURIComponent(cb)}`, true);
            });
          },
        },
        t("authorize.switchAccount"),
      ),
    ),
    el(
      "div",
      { className: "consent-section" },
      el("label", { className: "consent-section-label" }, t("authorize.workspaceLabel")),
      orgs.length > 0
        ? orgSelect.root
        : el("p", { className: "consent-empty-warn" }, t("authorize.noOrgs")),
      el("p", { className: "consent-hint" }, t("authorize.workspaceHint")),
    ),
    el(
      "div",
      { className: "consent-perms-card" },
      el("div", { className: "consent-perms-head" }, t("authorize.permissionsTitle", { client: clientName })),
      el(
        "ul",
        { className: "consent-perm-list" },
        ...permissions.filter((perm) => !resource || requestedScopes.includes(perm.scope)).map((perm) =>
          el(
            "li",
            { className: "consent-perm-row" },
            el("span", { className: "consent-perm-icon" }, icon(perm.iconName)),
            el(
              "div",
              { className: "consent-perm-body" },
              el(
                "div",
                { className: "consent-perm-top" },
                el("span", { className: "consent-perm-title" }, perm.title),
                el("code", { className: "consent-scope-code" }, perm.scope),
              ),
              el("p", { className: "consent-perm-desc" }, perm.desc),
            ),
          ),
        ),
      ),
    ),
    el(
      "div",
      { className: "consent-meta" },
      el("div", { className: "consent-meta-row" }, icon("lock"), el("span", null, t(resource ? "authorize.mcpTokenNotice" : "authorize.tokenNotice"))),
      el("div", { className: "consent-meta-row" }, icon("external"), el("span", { className: "consent-meta-uri" }, t("authorize.redirectNotice", { uri: redirectUri }))),
    ),
    el("div", { className: "consent-actions" }, denyBtn, approveBtn),
  );

  container.replaceChildren(el("main", { className: "center-canvas" }, card));
}
