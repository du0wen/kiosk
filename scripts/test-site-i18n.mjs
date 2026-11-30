import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { runInNewContext } from "node:vm";

const script = readFileSync(new URL("../apps/site/app.js", import.meta.url), "utf8");
const html = readFileSync(new URL("../apps/site/index.html", import.meta.url), "utf8");

function setup({ language = "en-US", saved = {}, blocked = false, fetch } = {}) {
  const document = {
    documentElement: {},
    addEventListener() {},
    querySelectorAll: () => [],
    getElementById: () => ({}),
  };
  let resetCopy;
  const site = runInNewContext(script + `
    ({ I18N, detectLocale, copyText, loadGithubStars, switchTo(locale) {
      currentLocale = locale;
      applyTranslations();
    } })
  `, {
    document,
    fetch,
    navigator: { language, clipboard: { writeText: async () => {} } },
    localStorage: {
      getItem(key) {
        if (blocked) throw new Error("Storage blocked");
        return saved[key];
      },
    },
    setTimeout(callback) { resetCopy = callback; },
  });
  return { ...site, document, resetCopy: () => resetCopy() };
}

test("the site's language preference takes precedence and accepts regional tags", () => {
  assert.equal(setup({ saved: { kiosk_site_locale: "en", kiosk_locale: "zh" } }).detectLocale(), "en");
  assert.equal(setup({ saved: { kiosk_locale: "zh-CN" } }).detectLocale(), "zh");
  assert.equal(setup({ saved: { kiosk_site_locale: "invalid", kiosk_locale: "zh" } }).detectLocale(), "zh");
  assert.equal(setup({ language: "zh-TW", blocked: true }).detectLocale(), "zh");
  assert.equal(setup({ language: "fr-FR" }).detectLocale(), "en");
});

test("both catalogs cover all localized HTML and switching updates the page title", () => {
  const { I18N, document, switchTo } = setup();
  assert.deepEqual(Object.keys(I18N.zh).sort(), Object.keys(I18N.en).sort());
  for (const [, key] of html.matchAll(/data-i18n(?:-aria-label|-content)?="([^"]+)"/g)) {
    assert.ok(I18N.en[key] && I18N.zh[key], key);
  }
  switchTo("zh");
  assert.equal(document.documentElement.lang, "zh-CN");
  assert.match(document.title, /[\u4e00-\u9fff]/);
  switchTo("en");
  assert.equal(document.documentElement.lang, "en");
  assert.match(document.title, /HTML Publishing/);
});

test("copy reset uses the active locale after a language switch", async () => {
  const site = setup();
  const classes = new Set();
  const button = { classList: classes };
  classes.remove = classes.delete;
  await site.copyText("npm install", button);
  assert.equal(button.textContent, "Copied");
  site.switchTo("zh");
  site.resetCopy();
  assert.equal(button.textContent, "复制");
});

test("the language chooser exposes both languages and starts collapsed", () => {
  assert.match(html, /aria-controls="lang-options"[^>]*aria-expanded="false"/);
  assert.match(html, /id="lang-options"[^>]*hidden/);
  assert.match(html, /data-site-locale="en"[^>]*aria-pressed="true"/);
  assert.match(html, /data-site-locale="zh"[^>]*aria-pressed="false"/);
});

test("local site assets resolve relative to the page", () => {
  const base = new URL("../apps/site/", import.meta.url);
  for (const [, path] of html.matchAll(/(?:src|href)="([^"]+\.(?:svg|css|js))"/g)) {
    assert.ok(path.startsWith("./"), path);
    assert.ok(readFileSync(new URL(path, base)).length > 0, path);
  }
});

test("every repository link includes the GitHub mark and a star count slot", () => {
  const links = [...html.matchAll(/<a\b[^>]*href="https:\/\/github\.com\/du0wen\/kiosk"[^>]*>([\s\S]*?)<\/a>/g)];
  assert.equal(links.length, 3);
  for (const [, content] of links) {
    assert.match(content, /src="\.\/github\.svg"/);
    assert.match(content, /data-github-stars[^>]*hidden/);
  }
});

test("a single GitHub response updates all star counts", async () => {
  let requests = 0;
  const site = setup({ fetch: async () => {
    requests++;
    return { ok: true, json: async () => ({ stargazers_count: 1234 }) };
  } });
  const badges = Array.from({ length: 3 }, () => {
    const count = {};
    return { hidden: true, count, querySelector: () => count };
  });
  site.document.querySelectorAll = () => badges;

  await site.loadGithubStars();

  assert.equal(requests, 1);
  for (const badge of badges) {
    assert.equal(badge.hidden, false);
    assert.equal(badge.count.textContent, "1,234");
  }
});
