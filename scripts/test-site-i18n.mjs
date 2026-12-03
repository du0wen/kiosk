import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { runInNewContext } from "node:vm";

const script = readFileSync(new URL("../apps/site/app.js", import.meta.url), "utf8");
const html = readFileSync(new URL("../apps/site/index.html", import.meta.url), "utf8");
const docs = readFileSync(new URL("../apps/site/docs.html", import.meta.url), "utf8");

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
  assert.equal(setup({ language: "zh-CN" }).detectLocale(), "en");
  assert.equal(setup({ language: "zh-TW", blocked: true }).detectLocale(), "en");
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
  assert.match(document.title, /Reports and Dashboards/);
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
  for (const [, path] of (html + docs).matchAll(/(?:src|href)="([^"]+\.(?:svg|css|js))"/g)) {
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

test("documentation links open English by default and switch to Chinese", () => {
  const links = [...(html + docs).matchAll(/href="([^"]+)" data-doc-zh="([^"]+)"/g)];
  assert.equal(links.length, 5);

  const elements = links.map(([, en, zh]) => ({
    dataset: { docZh: zh },
    getAttribute: () => en,
    href: en,
  }));
  const { document, switchTo } = setup();
  document.querySelectorAll = selector => selector === "[data-doc-zh]" ? elements : [];

  switchTo("zh");
  assert.deepEqual(elements.map(link => link.href), links.map(([, , zh]) => zh));
  switchTo("en");
  assert.deepEqual(elements.map(link => link.href), links.map(([, en]) => en));

  for (const [, en, zh] of links) {
    assert.match(en, /\/docs\/en\//);
    for (const url of [en, zh]) {
      const path = new URL(url).pathname.split("/blob/main/")[1];
      assert.ok(readFileSync(new URL("../" + decodeURIComponent(path), import.meta.url)).length > 0);
    }
  }
});

test("the homepage links to a bilingual documentation page", () => {
  assert.match(html, /href="\.\/docs\.html"/);
  const { I18N, document, switchTo } = setup();
  assert.match(docs, /data-page-title="docs.title"/);
  document.documentElement.dataset = { pageTitle: "docs.title" };
  for (const [, key] of docs.matchAll(/data-i18n(?:-aria-label|-content)?="([^"]+)"/g)) {
    assert.ok(I18N.en[key] && I18N.zh[key], key);
  }
  assert.deepEqual(Object.keys(I18N.en).sort(), Object.keys(I18N.zh).sort());
  for (const [, id] of docs.matchAll(/href="#([^"]+)"/g)) {
    assert.ok(docs.includes('id="' + id + '"'), id);
  }
  switchTo("zh");
  assert.equal(document.title, "Kiosk 文档");
  switchTo("en");
  assert.equal(document.title, "Kiosk Documentation");
});

test("the CLI guide documents how to install agent instructions", () => {
  assert.match(docs, /href="#agent-skill"/);
  assert.match(docs, /id="agent-skill"/);
  assert.match(docs, /kiosk install-skill<\/code>/);
  assert.match(docs, /kiosk install-skill --claude/);
  assert.match(docs, /kiosk install-skill --codex/);
  const { I18N } = setup();
  for (const dict of [I18N.en, I18N.zh]) {
    assert.match(dict["docs.skillClaude"], /\.claude\/skills\/kiosk\/SKILL\.md/);
    assert.match(dict["docs.skillCodex"], /\.agents\/skills\/kiosk\/SKILL\.md/);
  }
});

test("both pages share header links with a current-page marker", () => {
  const links = page => page.match(/<nav class="nav-links"[^>]*>([\s\S]*?)<\/nav>/)[1];
  const homeNav = links(html);
  const docsNav = links(docs);
  const withoutCurrent = nav => nav.replace(' aria-current="page"', '');
  assert.equal(withoutCurrent(homeNav), withoutCurrent(docsNav));
  assert.match(homeNav, /href="\.\/index\.html" aria-current="page"/);
  assert.match(docsNav, /href="\.\/docs\.html" aria-current="page"/);
  assert.match(docs, /class="brand" href="\.\/index\.html"/);
});

test("the docs root links to separate English and Chinese directories", () => {
  const docsRoot = new URL("../docs/", import.meta.url);
  const index = readFileSync(new URL("README.md", docsRoot), "utf8");
  assert.match(index, /\]\(en\/04-deployment\.md\)/);
  assert.match(index, /\]\(zh-CN\/README\.md\)/);
  const zhIndex = readFileSync(new URL("zh-CN/README.md", docsRoot), "utf8");
  assert.match(zhIndex, /\[English\]\(\.\.\/README\.md\)/);
  for (const [, path] of zhIndex.matchAll(/\]\((0\d-[^)]*\.md)\)/g)) {
    assert.ok(readFileSync(new URL("zh-CN/" + path, docsRoot)).length > 0, path);
  }
});

test("all numbered Chinese guides have indexed English counterparts", () => {
  const root = new URL("../docs/", import.meta.url);
  const readDoc = path => readFileSync(new URL(path, root), "utf8");
  const chinese = [...readDoc("zh-CN/README.md").matchAll(/\]\((0\d-[^)]*\.md)\)/g)];
  assert.equal(chinese.length, 10);
  const englishIndex = readDoc("README.md");
  for (const [, path] of chinese) {
    const match = readDoc("zh-CN/" + path).match(/\[English\]\(\.\.\/(en\/[^)]+)\)/);
    assert.ok(match, path);
    assert.ok(match[1].startsWith("en/" + path.slice(0, 3)), match[1]);
    assert.ok(englishIndex.includes("(" + match[1] + ")"), match[1]);
    assert.ok(readDoc(match[1]).includes("(../zh-CN/" + path + ")"), path);
  }
});

test("MCP setup comes before self-hosting in the docs contents and body", () => {
  assert.ok(docs.indexOf('href="#mcp"') < docs.indexOf('href="#self-host"'));
  assert.ok(docs.indexOf('id="mcp"') < docs.indexOf('id="self-host"'));
});
