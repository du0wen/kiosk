import { describe, it } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { matchRoute, buildQuery } from "./router.ts";
import { translate, listLocaleKeys, setLocale } from "./i18n.ts";
import { ApiClientError, createApiClient, formatBytes, formatDateTime } from "./api.ts";

describe("router helpers", () => {
  it("matches static and parameterized routes", () => {
    const m1 = matchRoute("/pages");
    assert.equal(m1.name, "pages");

    const m2 = matchRoute("/pages/abc123def456/history");
    assert.equal(m2.name, "page-history");
    assert.equal(m2.params.id, "abc123def456");

    const m3 = matchRoute("/invite/01936c00-0000-7000-8000-000000000001");
    assert.equal(m3.name, "invite");
    assert.equal(m3.params.invitationId, "01936c00-0000-7000-8000-000000000001");

    const m4 = matchRoute("/settings/branding");
    assert.equal(m4.name, "settings");
    assert.equal(m4.params.tab, "branding");

    const m5 = matchRoute("/settings/storage");
    assert.equal(m5.name, "admin");
    assert.equal(m5.params.section, "storage");

    const m6 = matchRoute("/admin");
    assert.equal(m6.name, "admin");
    assert.equal(m6.params.section, "overview");

    const m7 = matchRoute("/authorize", "?client_id=kiosk-cli&state=abc");
    assert.equal(m7.name, "authorize");
    assert.equal(m7.query.get("client_id"), "kiosk-cli");
  });

  it("builds clean query strings omitting empty/default values", () => {
    const qs = buildQuery({ q: "report", visibility: "", page: 2, empty: undefined });
    assert.equal(qs, "?q=report&page=2");
  });
});

describe("bilingual i18n & design spec compliance", () => {
  it("labels the authentication switch with the destination mode", () => {
    const source = fs.readFileSync(path.join(import.meta.dirname, "views", "standalone.ts"), "utf8");
    assert.ok(source.includes('t(isSignUp ? "auth.switchSignIn" : "auth.switchSignUp")'));
    assert.match(translate("zh", "auth.switchSignIn"), /返回登录/);
    assert.match(translate("zh", "auth.switchSignUp"), /立即注册/);
    assert.match(translate("en", "auth.switchSignIn"), /Sign in/);
    assert.match(translate("en", "auth.switchSignUp"), /Sign up/);
  });

  it("resolves zh and en keys with parameter interpolation", () => {
    assert.equal(translate("zh", "nav.pages"), "页面管理");
    assert.equal(translate("en", "nav.pages"), "Pages");
    assert.equal(
      translate("zh", "pages.showingCount", { count: 12 }),
      "共 12 个页面",
    );
  });

  it("maintains 100% key parity between zh and en dictionaries", () => {
    const zhKeys = listLocaleKeys("zh");
    const enKeys = listLocaleKeys("en");
    assert.deepEqual(zhKeys, enKeys);
    assert.ok(zhKeys.length >= 185, `expected comprehensive i18n coverage, got ${zhKeys.length} keys`);
    assert.equal(translate("zh", "settings.langTitle"), "界面语言");
    assert.equal(translate("en", "settings.langTitle"), "Interface language");
    assert.equal(translate("zh", "admin.newStorageBtn"), "新建存储配置");
    assert.equal(translate("en", "admin.newStorageBtn"), "Add storage profile");
    assert.equal(translate("zh", "admin.tabOverview"), "系统状态");
    assert.equal(translate("en", "admin.tabOverview"), "Status & Policy");
    assert.equal(translate("zh", "admin.tabStorage"), "存储配置");
    assert.equal(translate("en", "admin.tabStorage"), "Storage");
    assert.equal(translate("zh", "admin.tabReports"), "内容治理");
    assert.equal(translate("en", "admin.tabReports"), "Moderation");
    assert.equal(translate("zh", "admin.tabRecycle"), "回收站");
    assert.equal(translate("en", "admin.tabRecycle"), "Recycle Bin");
    assert.equal(translate("zh", "admin.defaultBadge"), "默认");
    assert.equal(translate("en", "admin.defaultBadge"), "Default");
    assert.equal(translate("zh", "admin.migKindBackfill"), "跨存储复制补齐");
    assert.equal(translate("zh", "admin.migKindRepoint"), "复制并切换指向");
    assert.equal(translate("zh", "admin.migKindOrphanScan"), "孤立对象扫描");
    assert.equal(translate("zh", "settings.dangerSection"), "工作区危险操作");
    assert.equal(translate("en", "settings.dangerSection"), "Danger zone");
    assert.equal(translate("zh", "authorize.title"), "授权 Kiosk CLI 访问");
    assert.equal(translate("en", "authorize.title"), "Authorize Kiosk CLI");
    assert.equal(translate("zh", "authorize.approveBtn"), "授权访问");
    assert.equal(translate("en", "authorize.approveBtn"), "Authorize Kiosk CLI");
  });

  it("formats dates according to active app locale rather than OS default", () => {
    const sample = "2026-11-29T15:30:00Z";
    setLocale("en");
    const enFormatted = formatDateTime(sample, "en");
    const zhFormatted = formatDateTime(sample, "zh");
    assert.notEqual(enFormatted, zhFormatted);
    assert.match(enFormatted, /2026/);
    assert.match(zhFormatted, /2026/);
  });

  it("forbids ad-hoc inline style objects and raw native <select> in views and shell (09-UI与样式规范 §5.5 & §5.7)", () => {
    const viewsDir = path.join(import.meta.dirname, "views");
    const targets = [
      path.join(import.meta.dirname, "main.ts"),
      ...fs.readdirSync(viewsDir).filter((f) => f.endsWith(".ts")).map((f) => path.join(viewsDir, f)),
    ];
    for (const filePath of targets) {
      const name = path.relative(import.meta.dirname, filePath);
      const src = fs.readFileSync(filePath, "utf8");
      if (name.startsWith("views/")) {
        assert.equal(
          /\bstyle\s*:/.test(src),
          false,
          `${name} must not contain inline style objects; use semantic CSS classes`,
        );
      }
      assert.equal(
        /\bel\(\s*["']select["']/.test(src),
        false,
        `${name} must use unified selectBox() instead of raw native <select>`,
      );
    }

    const css = fs.readFileSync(path.join(import.meta.dirname, "styles.css"), "utf8");
    assert.match(css, /\.mobile-topbar\b/, "styles.css must define .mobile-topbar for narrow viewports");
    assert.match(css, /\.sidebar-backdrop\b/, "styles.css must define .sidebar-backdrop for off-canvas drawer");
    assert.match(css, /\.table-scroll\b/, "styles.css must define .table-scroll for responsive horizontal table scrolling");
    assert.match(css, /\.health-banner\b/, "styles.css must define .health-banner for system status overview");
    assert.match(css, /\.status-dot\b/, "styles.css must define .status-dot traffic-light indicator");
    assert.match(
      css,
      /\.field\s*\{[^}]*grid-template-columns:\s*minmax\(0,\s*1fr\)[^}]*min-width:\s*0/s,
      ".field must constrain grid track with minmax(0, 1fr) and min-width: 0 so selectBox never overflows .form-grid-2",
    );
    assert.match(
      css,
      /\.select-trigger\s*\{[^}]*min-width:\s*0/s,
      ".select-trigger must set min-width: 0 to allow ellipsis truncation inside 2-column form grids",
    );
  });
});

describe("OpenAPI fetch client", () => {
  it("parses unified error envelope into ApiClientError", async () => {
    const mockFetch: typeof fetch = async () =>
      new Response(
        JSON.stringify({
          error: {
            code: "quota_exceeded",
            message: "Max pages reached",
            quota: "maxPages",
            current: 500,
            limit: 500,
          },
        }),
        { status: 409, headers: { "Content-Type": "application/json" } },
      );

    const api = createApiClient("", mockFetch);
    await assert.rejects(
      () => api.getMe(),
      (err: unknown) => {
        assert.ok(err instanceof ApiClientError);
        assert.equal(err.status, 409);
        assert.equal(err.code, "quota_exceeded");
        assert.equal(err.quota, "maxPages");
        return true;
      },
    );
  });

  it("formats byte sizes cleanly", () => {
    assert.equal(formatBytes(512), "512 B");
    assert.equal(formatBytes(2048), "2.0 KB");
    assert.equal(formatBytes(2 * 1024 * 1024), "2.0 MB");
  });

  it("encodes non-ASCII page titles safely for browser fetch headers", async () => {
    let seenHeaders: Headers | null = null;
    const mockFetch: typeof fetch = async (_input, init) => {
      seenHeaders = new Headers(init?.headers);
      return new Response(JSON.stringify({ id: "abc123def456", url: "http://localhost:58671/v/abc123def456" }), {
        status: 201,
        headers: { "Content-Type": "application/json" },
      });
    };
    const api = createApiClient("", mockFetch);
    await api.publishPage("<h1>中文</h1>", "Kiosk v2 性能与架构概览", "public");
    assert.ok(seenHeaders);
    assert.equal((seenHeaders as Headers).get("X-Kiosk-Title-Encoding"), "uri");
    assert.equal(decodeURIComponent((seenHeaders as Headers).get("X-Kiosk-Title") || ""), "Kiosk v2 性能与架构概览");
  });

  it("sends storage profile update and migration payloads to OpenAPI admin endpoints", async () => {
    const calls: Array<{ method: string; url: string; body: string }> = [];
    const mockFetch: typeof fetch = async (input, init) => {
      calls.push({
        method: init?.method || "GET",
        url: String(input),
        body: typeof init?.body === "string" ? init.body : "",
      });
      return new Response(JSON.stringify({ id: "prof-1", status: "healthy", migrations: [] }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    };
    const api = createApiClient("", mockFetch);
    await api.updateStorageProfile("prof-1", { name: "R2 Prod", config: { region: "auto", bucket: "kiosk" } });
    await api.listStorageMigrations();
    await api.createStorageMigration({ kind: "backfill", sourceProfileId: "prof-0", targetProfileId: "prof-1" });
    await api.listAdminDeletedPages("demo");
    await api.adminRestorePage("lDHaZZgt8cB1");
    await api.listTemplateVersions("exec-report");
    await api.restoreTemplateVersion("exec-report", 1);

    assert.equal(calls.length, 7);
    assert.equal(calls[0].method, "PATCH");
    assert.equal(calls[0].url, "/api/admin/storage/profiles/prof-1");
    assert.equal(calls[1].url, "/api/admin/storage/migrations");
    assert.equal(calls[2].method, "POST");
    assert.equal(calls[2].url, "/api/admin/storage/migrations");
    assert.equal(calls[3].url, "/api/admin/pages/deleted?q=demo");
    assert.equal(calls[4].method, "POST");
    assert.equal(calls[4].url, "/api/admin/pages/lDHaZZgt8cB1/restore");
    assert.equal(calls[5].url, "/api/v1/templates/exec-report/versions");
    assert.equal(calls[6].method, "POST");
    assert.equal(calls[6].url, "/api/v1/templates/exec-report/versions/1/restore");
  });
});
