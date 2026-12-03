const SITE_CONFIG = {
  appUrl: "https://app.kioskai.dev",
  mcpUrl: "https://app.kioskai.dev/mcp",
  githubApiUrl: "https://api.github.com/repos/du0wen/kiosk",
  npmRegistryUrl: "https://registry.npmjs.org/@kioskai/cli/latest",
  releasesUrl: "https://github.com/du0wen/kiosk/releases",
};

const INSTALL_SNIPPETS = {
  npm: `npm install -g @kioskai/cli`,
  unix: `curl --proto '=https' --tlsv1.2 -LsSf https://github.com/du0wen/kiosk/releases/latest/download/kiosk-cli-installer.sh | sh`,
  windows: `powershell -ExecutionPolicy ByPass -c "irm https://github.com/du0wen/kiosk/releases/latest/download/kiosk-cli-installer.ps1 | iex"`,
  docker: `git clone https://github.com/du0wen/kiosk.git\ncd kiosk/deploy\ncp .env.example .env\ndocker compose up -d`,
  go: `go install github.com/du0wen/kiosk/cmd/kiosk@latest`,
};

const MCP_SNIPPET = `{
  "mcpServers": {
    "kiosk": {
      "type": "http",
      "url": "${SITE_CONFIG.mcpUrl}",
      "headers": {
        "Authorization": "Bearer kiosk_api_..."
      }
    }
  }
}`;

const I18N = {
  en: {
    "nav.home": "Home",
    "nav.docs": "Docs",
    "docs.title": "Kiosk Documentation",
    "docs.description": "Kiosk guides for CLI usage, agent setup, self-hosting, and MCP.",
    "docs.skillTitle": "Teach an agent to use the CLI",
    "docs.skillIntro": "Installing the CLI makes the kiosk command available. To give Claude Code or Codex publishing instructions, sign in with kiosk login and run this command from the project where your agent works.",
    "docs.skillClaude": "Claude Code: kiosk install-skill --claude writes .claude/skills/kiosk/SKILL.md.",
    "docs.skillCodex": "Codex: kiosk install-skill --codex writes .agents/skills/kiosk/SKILL.md.",
    "docs.skillPrompt": "Run the command without flags to set up both. Start a new agent session in the same project and ask “Publish dashboard.html to Kiosk and return the share URL.” Agents can also fetch organization Markdown style guides on demand via kiosk templates and kiosk template <slug> --raw.",
    "docs.quickstart": "Quick start",
    "docs.selfHost": "Self-hosting",
    "docs.mcp": "Connect via MCP",
    "docs.contents": "On this page",
    "docs.install": "Install the CLI with npm. The installer downloads the native binary for your platform.",
    "docs.publish": "Sign in, then publish a self-contained HTML file. The CLI prints a shareable URL. Published pages are private to your organization by default.",
    "docs.deploy": "Clone the repository and copy the example environment file. Before starting Docker Compose, set APP_ORIGIN, SERVE_ORIGIN, POSTGRES_PASSWORD, and MASTER_KEY in the copied file.",
    "docs.origins": "In production, use two separate registrable HTTPS domains for the console and isolated content serving. Open /setup on APP_ORIGIN to create your administrator account and workspace.",
    "docs.deploymentReference": "Deployment reference on GitHub →",
    "docs.mcpSetup": "Connect remote MCP clients using browser OAuth (selecting a workspace on authorization), or create an API token in the console and adapt the snippet below. On a self-hosted instance, use your APP_ORIGIN followed by /mcp.",
    "docs.apiReference": "API and MCP reference on GitHub →",
    "docs.start": "After editing .env, start the services.",
    "page.title": "Kiosk — Share AI-Generated Reports and Dashboards Safely",
    "page.description": "Publish AI-generated reports, dashboards, and interactive HTML from Claude Code, Codex, and Cursor as organization-private or public links with sandboxing and watermarks.",
    "page.socialTitle": "Kiosk — Share AI-generated reports and dashboards safely",
    "page.socialDescription": "Self-hosted publishing layer for AI coding agents with isolated rendering, organization permissions, watermarks, style guides, and native MCP.",
    "nav.primary": "Primary",
    "nav.language": "Language",
    "preview.watermark": "ACME · INTERNAL",
    "arch.appDomain": "Workspace & Access",
    "arch.serveDomain": "Content Sandbox",
    "nav.features": "Capabilities",
    "nav.security": "Security",
    "nav.mcp": "MCP",
    "nav.console": "Open Console",
    "hero.badge": "Open Source · MIT License",
    "hero.title": "Share AI-generated reports and dashboards safely.",
    "hero.sub": "Publish interactive reports, dashboards, and prototypes from Claude Code, Codex, and Cursor to organization-private links with sandboxed viewing, dynamic watermarks, style guides, and native MCP.",
    "hero.ctaPrimary": "Launch Console",
    "hero.ctaGithub": "View on GitHub",
    "hero.ctaSelfHost": "Self-Host Guide",
    "preview.termLine1": "Uploading 42.8 KB to Acme Workspace...",
    "preview.termLine2": "Published",
    "preview.termLine3": "(private to your org — add --public to share publicly)",
    "preview.shellBadge1": "Org-Private · Watermarked",
    "preview.shellBadge2": "Zero External Tracking",
    "preview.metric1": "ARR",
    "preview.metric2": "Net Retention",
    "preview.metric3": "Active Teams",
    "preview.metric4": "QoQ Growth",
    "features.kicker": "Capabilities",
    "features.title": "Built for calm, secure team sharing",
    "features.sub": "Move generated dashboards, reports, and interactive prototypes out of local chats into a workspace your team can trust.",
    "f1.title": "Isolated by Default",
    "f1.desc": "Every shared page renders in an isolated sandbox with external network calls blocked, protecting your workspace from untrusted scripts and tracking.",
    "f2.title": "Team Access & Watermarks",
    "f2.desc": "Pages stay organization-private by default, with viewer-traceable full-page or footer watermarks enforced across online viewing and exports.",
    "f3.title": "Style Guides for AI Agents",
    "f3.desc": "Curate versioned Markdown style guides with one-click rollback so coding agents follow your team’s visual standards whenever requested.",
    "f4.title": "Native MCP & CLI Workflow",
    "f4.desc": "Connect Claude Desktop, Claude Code, Cursor, or Codex via browser OAuth or API tokens, and update the same share URL in place as files iterate.",
    "f5.title": "Lightweight Self-Hosting",
    "f5.desc": "Deploy a single lightweight binary with built-in console, flexible local or S3-compatible storage, version history, and recycle-bin recovery.",
    "f6.title": "Multi-Format Export",
    "f6.desc": "Export any page to clean Markdown or standalone HTML out of the box, or enable optional PDF, PNG, and JPEG rendering.",
    "arch.kicker": "Security Model",
    "arch.title": "Defense-in-depth isolation by default",
    "arch.sub": "Generated HTML never shares cookies, credentials, or outbound network access with your workspace console.",
    "arch.appTitle": "Permissions, Viewer & Exports",
    "arch.app1": "Role-based organization access, invitations, and audit logs",
    "arch.app2": "Branded viewer with fullscreen reading and policy-gated exports",
    "arch.app3": "Short-lived page-bound access gates for private shares",
    "arch.app4": "Browser OAuth and scoped tokens for CLI and MCP agents",
    "arch.bridge": "Isolated Sandbox",
    "arch.serveTitle": "Zero-Network Rendering",
    "arch.serve1": "Runs on an isolated domain with zero cookies or local storage",
    "arch.serve2": "Blocks external scripts, trackers, and outbound network calls",
    "arch.serve3": "Embed-only rendering with server-enforced viewer watermarks",
    "arch.serve4": "Physically separated from account sessions and admin controls",
    "install.kicker": "Quick Start",
    "install.title": "Install in seconds, self-host anywhere",
    "install.sub": "Prebuilt static Go binaries for macOS, Linux, and Windows via npm or GitHub Releases, or self-host the entire stack with Docker Compose.",
    "install.tabNpm": "npm",
    "install.tabUnix": "macOS / Linux",
    "install.tabWin": "Windows",
    "install.tabDocker": "Docker Compose",
    "install.tabGo": "Go Install",
    "mcp.kicker": "AI Agent Integration",
    "mcp.title": "Connect your coding assistant via MCP",
    "mcp.sub": "Register Kiosk once in Claude Desktop, Claude Code, Cursor, or Codex, then ask your agent to publish generated HTML directly to your workspace.",
    "mcp.docsLink": "Read API & MCP specification →",
    "copy": "Copy",
    "copied": "Copied",
    "footer.copy": "MIT Licensed · Built for AI coding workflows",
    "footer.docs": "Self-Hosting",
    "footer.mcp": "API & MCP",
    "footer.security": "Security",
    "footer.releases": "Releases",
    "footer.github": "GitHub",
    "github.stars": "Stars",
  },
  zh: {
    "nav.home": "首页",
    "nav.docs": "文档",
    "docs.title": "Kiosk 文档",
    "docs.description": "Kiosk 的 CLI 使用、Agent 配置、自托管部署和 MCP 接入指南。",
    "docs.skillTitle": "让 Agent 使用 CLI",
    "docs.skillIntro": "安装 CLI 后可以运行 kiosk 命令。先用 kiosk login 登录，再在 Agent 工作的项目目录运行以下命令，为 Claude Code 或 Codex 添加发布指引。",
    "docs.skillClaude": "Claude Code：kiosk install-skill --claude 会写入 .claude/skills/kiosk/SKILL.md。",
    "docs.skillCodex": "Codex：kiosk install-skill --codex 会写入 .agents/skills/kiosk/SKILL.md。",
    "docs.skillPrompt": "直接运行该命令会同时配置两者。然后在同一项目开启新的 Agent 会话，并说「把 dashboard.html 发布到 Kiosk，把分享链接发给我」。Agent 也可在需要时通过 kiosk templates 与 kiosk template <slug> --raw 按需拉取组织风格规范。",
    "docs.quickstart": "快速开始",
    "docs.selfHost": "自托管部署",
    "docs.mcp": "接入 MCP",
    "docs.contents": "本页目录",
    "docs.install": "使用 npm 安装命令行工具。安装程序会下载适合当前系统的原生二进制。",
    "docs.publish": "登录后发布一个自包含 HTML 文件，命令行会输出分享链接。发布的页面默认仅组织内可见。",
    "docs.deploy": "克隆仓库并复制环境变量示例。启动 Docker Compose 前，在复制的文件中设置 APP_ORIGIN、SERVE_ORIGIN、POSTGRES_PASSWORD 和 MASTER_KEY。",
    "docs.origins": "生产环境下，控制台与隔离内容渲染域应使用两个独立可注册的 HTTPS 域名。访问 APP_ORIGIN 下的 /setup 创建管理员账号和工作区。",
    "docs.deploymentReference": "在 GitHub 查看部署参考 →",
    "docs.mcpSetup": "远程 MCP 客户端支持通过浏览器 OAuth 直接授权（并在授权页选择工作区），也可在控制台创建 API 令牌后按下方配置接入。自托管时请使用你自己的 APP_ORIGIN 并加上 /mcp。",
    "docs.apiReference": "在 GitHub 查看 API 与 MCP 契约 →",
    "docs.start": "编辑 .env 后启动服务。",
    "page.title": "Kiosk — 把 AI 生成的报告与看板安全分享给团队",
    "page.description": "将 Claude Code、Codex 与 Cursor 生成的分析报告、数据看板与交互式 HTML 一键发布为组织私有或公开分享链接，默认沙盒隔离与水印保护。",
    "page.socialTitle": "Kiosk — 把 AI 生成的报告与看板安全分享给团队",
    "page.socialDescription": "面向 AI 编码代理的自托管交付物发布层，提供沙盒隔离渲染、组织权限、动态水印、风格规范与原生 MCP。",
    "nav.primary": "主导航",
    "nav.language": "语言",
    "preview.watermark": "ACME · 内部",
    "arch.appDomain": "工作区与权限层",
    "arch.serveDomain": "独立内容沙盒",
    "nav.features": "核心特性",
    "nav.security": "安全架构",
    "nav.mcp": "MCP 集成",
    "nav.console": "打开控制台",
    "hero.badge": "开源项目 · MIT 协议",
    "hero.title": "把 AI 生成的报告与看板，安全分享给团队。",
    "hero.sub": "将 Claude Code、Codex、Cursor 生成的交互式报告、数据看板与原型一键发布为组织私有或公开链接，内置沙盒隔离、动态防泄露水印、风格规范与原生 MCP。",
    "hero.ctaPrimary": "进入在线控制台",
    "hero.ctaGithub": "访问代码仓库",
    "hero.ctaSelfHost": "自托管部署指南",
    "preview.termLine1": "正在上传 42.8 KB 至 Acme 工作区...",
    "preview.termLine2": "发布成功",
    "preview.termLine3": "（仅当前组织可见 — 添加 --public 可公开分享）",
    "preview.shellBadge1": "组织私有 · 水印保护",
    "preview.shellBadge2": "禁止外部跟踪",
    "preview.metric1": "年度经常性收入",
    "preview.metric2": "净留存率",
    "preview.metric3": "活跃团队",
    "preview.metric4": "环比增长",
    "features.kicker": "核心能力",
    "features.title": "为安静、可靠的团队分享而设计",
    "features.sub": "把本地对话里的数据看板、分析报告与交互原型带进团队工作区，无需担心脚本安全或繁重运维。",
    "f1.title": "默认沙盒安全隔离",
    "f1.desc": "所有分享页面均在独立沙盒中渲染并阻断外部网络请求，防止不可信脚本或隐藏像素泄露团队数据。",
    "f2.title": "组织权限与动态水印",
    "f2.desc": "页面默认仅组织成员可访问，支持带浏览者溯源的全屏或页脚水印，并在在线浏览与导出时同步强制生效。",
    "f3.title": "面向 Agent 的风格规范",
    "f3.desc": "沉淀支持版本回滚的 Markdown 风格规范，AI 代理可在需要时按需拉取，输出统一质感的交付物。",
    "f4.title": "原生 MCP 与 CLI 闭环",
    "f4.desc": "支持浏览器 OAuth 或 API 令牌接入 Claude Desktop、Claude Code、Cursor 与 Codex，文件迭代后原地覆盖同一分享链接。",
    "f5.title": "轻量单二进制自托管",
    "f5.desc": "开箱自带控制台与多后端存储，支持历史版本回滚与回收站恢复，极低资源占用即可稳定运行。",
    "f6.title": "多格式离线导出",
    "f6.desc": "开箱支持导出干净的 Markdown 与自包含 HTML，也可按需启用 PDF、PNG 与 JPEG 高清渲染导出。",
    "arch.kicker": "安全模型",
    "arch.title": "默认开启纵深隔离边界",
    "arch.sub": "AI 生成的页面永远不会与你的工作区控制台共享登录凭证或外部网络权限。",
    "arch.appTitle": "权限管控、查看器与导出",
    "arch.app1": "基于角色的组织成员权限、邀请机制与操作审计日志",
    "arch.app2": "带全屏沉浸阅读与权限受控导出的品牌查看外壳",
    "arch.app3": "为私有分享实时签发绑定单页的短效访问凭证",
    "arch.app4": "面向 CLI 与 MCP 代理的浏览器 OAuth 授权与分级令牌",
    "arch.bridge": "独立沙盒隔离",
    "arch.serveTitle": "零外网受控渲染",
    "arch.serve1": "运行于独立隔离域名，不携带任何 Cookie 与本地存储",
    "arch.serve2": "默认阻断外链脚本、统计跟踪与一切对外网络请求",
    "arch.serve3": "仅限查看器内嵌加载，服务端强制注入防绕过水印",
    "arch.serve4": "与账号会话、API 令牌及系统管理接口物理隔绝",
    "install.kicker": "快速上手",
    "install.title": "秒级安装命令行，随处私有化部署",
    "install.sub": "支持通过 npm 或安装脚本一键获取预编译静态二进制，也可通过 Docker Compose 在自有服务器分钟级拉起全套服务。",
    "install.tabNpm": "npm",
    "install.tabUnix": "macOS / Linux",
    "install.tabWin": "Windows",
    "install.tabDocker": "Docker Compose",
    "install.tabGo": "Go 源码安装",
    "mcp.kicker": "AI 助手集成",
    "mcp.title": "通过 MCP 接入你的编码工具",
    "mcp.sub": "在 Claude Desktop、Claude Code、Cursor 或 Codex 中配置一次，即可让智能体将生成的 HTML 直接发布到所属工作区。",
    "mcp.docsLink": "查阅完整 API 与 MCP 契约文档 →",
    "copy": "复制",
    "copied": "已复制",
    "footer.copy": "MIT 开源协议 · 专为 AI 编码工作流打造",
    "footer.docs": "部署运维指南",
    "footer.mcp": "API 与 MCP 契约",
    "footer.security": "安全策略",
    "footer.releases": "版本发布",
    "footer.github": "代码仓库",
    "github.stars": "星标数",
  },
};

function normalizeLocale(locale) {
  const language = locale?.toLowerCase().split("-")[0];
  if (language === "zh" || language === "en") return language;
}

function detectLocale() {
  try {
    const saved = normalizeLocale(localStorage.getItem("kiosk_site_locale"))
      || normalizeLocale(localStorage.getItem("kiosk_locale"));
    if (saved) return saved;
  } catch {
    // A browser can block access to local storage.
  }
  return "en";
}

let currentLocale = detectLocale();
let currentTab = "npm";

function applyTranslations() {
  const dict = I18N[currentLocale];
  document.documentElement.lang = currentLocale === "zh" ? "zh-CN" : "en";
  document.title = dict[document.documentElement.dataset?.pageTitle || "page.title"];

  for (const el of document.querySelectorAll("[data-i18n]")) {
    el.textContent = dict[el.getAttribute("data-i18n")];
  }
  for (const el of document.querySelectorAll("[data-i18n-aria-label]")) {
    el.setAttribute("aria-label", dict[el.getAttribute("data-i18n-aria-label")]);
  }
  for (const el of document.querySelectorAll("[data-i18n-content]")) {
    el.setAttribute("content", dict[el.getAttribute("data-i18n-content")]);
  }

  for (const link of document.querySelectorAll("[data-doc-zh]")) {
    link.dataset.docEn ||= link.getAttribute("href");
    link.href = currentLocale === "zh" ? link.dataset.docZh : link.dataset.docEn;
  }

  const langLabel = document.getElementById("lang-label");
  langLabel.lang = document.documentElement.lang;
  langLabel.textContent = currentLocale === "zh" ? "简体中文" : "English";
  for (const option of document.querySelectorAll("[data-site-locale]")) {
    option.setAttribute("aria-pressed", String(option.dataset.siteLocale === currentLocale));
  }

  for (const btn of document.querySelectorAll("[data-copy-btn]")) {
    btn.textContent = btn.classList.contains("copied") ? dict.copied : dict.copy;
  }
}

function setInstallTab(tab) {
  currentTab = tab;
  const codeEl = document.getElementById("install-code");
  if (codeEl) codeEl.textContent = INSTALL_SNIPPETS[tab] || INSTALL_SNIPPETS.npm;
  for (const btn of document.querySelectorAll("[data-tab]")) {
    btn.classList.toggle("active", btn.getAttribute("data-tab") === tab);
  }
}

async function copyText(text, btn) {
  try {
    await navigator.clipboard.writeText(text);
    btn.classList.add("copied");
    btn.textContent = I18N[currentLocale].copied;
    setTimeout(() => {
      btn.classList.remove("copied");
      btn.textContent = I18N[currentLocale].copy;
    }, 1800);
  } catch {
    // Clipboard unavailable
  }
}

function setupLanguagePicker() {
  const picker = document.getElementById("language-picker");
  const trigger = document.getElementById("lang-toggle");
  const panel = document.getElementById("lang-options");
  const options = [...panel.querySelectorAll("[data-site-locale]")];

  function setOpen(open) {
    panel.hidden = !open;
    trigger.setAttribute("aria-expanded", String(open));
  }

  function openPicker() {
    setOpen(true);
    options.find(option => option.dataset.siteLocale === currentLocale).focus();
  }

  trigger.addEventListener("click", () => {
    if (panel.hidden) openPicker();
    else setOpen(false);
  });

  for (const option of options) {
    option.addEventListener("click", () => {
      currentLocale = option.dataset.siteLocale;
      try {
        localStorage.setItem("kiosk_site_locale", currentLocale);
      } catch {
        // The current page still switches when storage is blocked.
      }
      applyTranslations();
      setOpen(false);
      trigger.focus();
    });
  }

  picker.addEventListener("keydown", event => {
    if (event.key === "Escape" && !panel.hidden) {
      event.preventDefault();
      setOpen(false);
      trigger.focus();
    }
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      if (panel.hidden || event.target === trigger) {
        openPicker();
      } else {
        const direction = event.key === "ArrowDown" ? 1 : -1;
        const index = options.indexOf(event.target);
        options[(index + direction + options.length) % options.length].focus();
      }
    }
  });

  picker.addEventListener("focusout", event => {
    if (!picker.contains(event.relatedTarget)) setOpen(false);
  });
  document.addEventListener("pointerdown", event => {
    if (!picker.contains(event.target)) setOpen(false);
  });
}

async function loadGithubStars() {
  try {
    const response = await fetch(SITE_CONFIG.githubApiUrl, { credentials: "omit" });
    if (!response.ok) return;
    const { stargazers_count: count } = await response.json();
    if (!Number.isSafeInteger(count) || count < 0) return;

    const formatted = new Intl.NumberFormat("en").format(count);
    for (const badge of document.querySelectorAll("[data-github-stars]")) {
      badge.querySelector("[data-github-star-count]").textContent = formatted;
      badge.hidden = false;
    }
  } catch {
    // The repository links remain available when GitHub's API is unreachable.
  }
}

async function loadNpmVersion() {
  try {
    const response = await fetch(SITE_CONFIG.npmRegistryUrl, { credentials: "omit" });
    if (!response.ok) return;
    const { version } = await response.json();
    if (typeof version !== "string" || !/^\d+\.\d+\.\d+/.test(version)) return;

    for (const el of document.querySelectorAll("[data-npm-version-badge]")) {
      el.textContent = ` · v${version}`;
      el.hidden = false;
    }
    for (const el of document.querySelectorAll("[data-npm-version-cli]")) {
      el.textContent = `kiosk v${version}`;
    }
  } catch {
    // Keep clean version-less defaults when npm is unreachable.
  }
}

document.addEventListener("DOMContentLoaded", () => {
  for (const el of document.querySelectorAll("[data-app-link]")) {
    el.setAttribute("href", SITE_CONFIG.appUrl);
  }

  const mcpEl = document.getElementById("mcp-code");
  if (mcpEl) mcpEl.textContent = MCP_SNIPPET;

  setInstallTab(currentTab);
  applyTranslations();

  setupLanguagePicker();
  void loadGithubStars();
  void loadNpmVersion();

  for (const btn of document.querySelectorAll("[data-tab]")) {
    btn.addEventListener("click", () => {
      setInstallTab(btn.getAttribute("data-tab"));
    });
  }

  const heroCopyBtn = document.getElementById("hero-copy-btn");
  if (heroCopyBtn) {
    heroCopyBtn.addEventListener("click", () => copyText(INSTALL_SNIPPETS.npm, heroCopyBtn));
  }

  const installCopyBtn = document.getElementById("install-copy-btn");
  if (installCopyBtn) {
    installCopyBtn.addEventListener("click", () => copyText(INSTALL_SNIPPETS[currentTab], installCopyBtn));
  }

  const mcpCopyBtn = document.getElementById("mcp-copy-btn");
  if (mcpCopyBtn) {
    mcpCopyBtn.addEventListener("click", () => copyText(MCP_SNIPPET, mcpCopyBtn));
  }
});
