const SITE_CONFIG = {
  appUrl: "https://app.kioskai.dev",
  mcpUrl: "https://app.kioskai.dev/mcp",
  githubApiUrl: "https://api.github.com/repos/du0wen/kiosk",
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
    "docs.skillPrompt": "Run the command without flags to set up both. Start a new agent session in the same project and ask “Publish dashboard.html to Kiosk and return the share URL.”",
    "docs.quickstart": "Quick start",
    "docs.selfHost": "Self-hosting",
    "docs.mcp": "Connect via MCP",
    "docs.contents": "On this page",
    "docs.install": "Install the CLI with npm. The installer downloads the native binary for your platform.",
    "docs.publish": "Sign in, then publish a self-contained HTML file. The CLI prints a shareable URL. Published pages are private to your organization by default.",
    "docs.deploy": "Clone the repository and copy the example environment file. Before starting Docker Compose, set APP_ORIGIN, SERVE_ORIGIN, POSTGRES_PASSWORD, and MASTER_KEY in the copied file.",
    "docs.origins": "In production, use two separate registrable HTTPS domains for the console and raw HTML serving. Open /setup on APP_ORIGIN to create your administrator account and workspace.",
    "docs.deploymentReference": "Deployment reference on GitHub →",
    "docs.mcpSetup": "Create an API token in the console. Adapt this configuration for your MCP client and replace the example token. On a self-hosted instance, use your APP_ORIGIN followed by /mcp.",
    "docs.apiReference": "API and MCP reference on GitHub →",
    "docs.start": "After editing .env, start the services.",
    "page.title": "Kiosk — Self-Contained HTML Publishing for AI Coding Workflows",
    "page.description": "Single-binary Go server and CLI for publishing AI-generated single-page HTML artifacts into shareable, organization-scoped URLs with zero-network CSP isolation, multi-backend storage, and native MCP.",
    "page.socialTitle": "Kiosk — Publish AI-generated HTML with zero-network isolation",
    "page.socialDescription": "Open-source Go HTML publishing platform for Claude Code, Codex, and Cursor with double-origin isolation, zero-framework SPA, org templates, and native MCP.",
    "nav.primary": "Primary",
    "nav.language": "Language",
    "preview.sandbox": "sandbox",
    "preview.watermark": "ACME · INTERNAL",
    "arch.serveDomain": "SERVE_ORIGIN · isolated domain",
    "nav.features": "Capabilities",
    "nav.security": "Security",
    "nav.mcp": "MCP",
    "nav.console": "Open Console",
    "hero.badge": "Open Source · MIT License · v2.0.1",
    "hero.title": "Publish AI-generated HTML with zero-network isolation.",
    "hero.sub": "Turn single-file HTML artifacts from Claude Code, Codex, and Cursor into shareable, organization-scoped URLs backed by a single Go binary, strict double-origin CSP sandboxing, full-page watermarks, and native MCP.",
    "hero.ctaPrimary": "Launch Console",
    "hero.ctaGithub": "View on GitHub",
    "hero.ctaSelfHost": "Self-Host Guide",
    "preview.termLine1": "Uploading 42.8 KB to Acme Workspace (org-private)...",
    "preview.termLine2": "Published",
    "preview.shellBadge1": "Org-Private · Signed Gate",
    "preview.shellBadge2": "CSP: default-src 'none'",
    "preview.metric1": "Server Memory",
    "preview.metric2": "SPA Bundle",
    "preview.metric3": "Outbound Calls",
    "preview.metric4": "Export Formats",
    "features.kicker": "Capabilities",
    "features.title": "Re-engineered in Go for calm, reliable self-hosting",
    "features.sub": "Move generated dashboards, reports, and interactive prototypes out of local chats without exposing your domain to XSS, cookie theft, or heavy runtime overhead.",
    "f1.title": "Double-Origin & Zero-Network CSP",
    "f1.desc": "Console sessions are locked to APP_ORIGIN via __Host- cookies. User HTML runs on an isolated SERVE_ORIGIN inside sandboxed iframes blocking all outbound network requests.",
    "f2.title": "Single-Binary Go Server & CLI",
    "f2.desc": "kioskd embeds a 33 KB zero-framework TypeScript SPA and SQL migrations into one static binary; kiosk CLI ships native builds for macOS, Linux, and Windows.",
    "f3.title": "Stateless MCP & OpenAPI 3.0.3",
    "f3.desc": "Connect Claude Desktop, Claude Code, Cursor, or Codex directly to POST /mcp with scoped API tokens, backed by a single frozen OpenAPI 3.0.3 contract.",
    "f4.title": "Org Templates & Full-Page Watermarks",
    "f4.desc": "Curate versioned HTML style templates with one-click rollback, customize organization branding, and enforce tamper-resistant diagonal viewer watermarks.",
    "f5.title": "Multi-Backend Storage & Recycle Bin",
    "f5.desc": "Configure Local Disk, S3, Cloudflare R2, MinIO, or Vercel Blob online with AES-256-GCM credential encryption, live object migration, and soft-delete recovery.",
    "f6.title": "Optional Air-Gapped Renderer",
    "f6.desc": "Export Markdown and self-contained HTML natively in Go with zero external dependencies, or enable the isolated Playwright profile for pixel-accurate PDF, PNG, and JPEG.",
    "arch.kicker": "Security Architecture",
    "arch.title": "Defense-in-depth isolation by default",
    "arch.sub": "Arbitrary AI-generated HTML never shares an origin, cookie jar, or outbound network surface with your workspace console.",
    "arch.appTitle": "Console, API & Branded Shell",
    "arch.app1": "Embedded zero-framework SPA, OIDC/password auth, and multi-org RBAC",
    "arch.app2": "__Host- session cookies strictly bound to APP_ORIGIN",
    "arch.app3": "OpenAPI 3.0.3 REST endpoints, stateless /mcp, and /v/{id} branded viewer",
    "arch.app4": "Mints short-lived HMAC serve tokens for organization-private pages",
    "arch.bridge": "Sandboxed iframe + HMAC Token",
    "arch.serveTitle": "Stateless Zero-Network Serving",
    "arch.serve1": "Separate origin with zero cookies and zero persistent browser storage",
    "arch.serve2": "Strict CSP: default-src 'none'; connect-src 'none'; form-action 'none'",
    "arch.serve3": "Verifies signed HMAC token gate before serving organization-private HTML",
    "arch.serve4": "Physically isolated from console credentials, API tokens, and admin routes",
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
    "docs.skillPrompt": "直接运行该命令会同时配置两者。然后在同一项目开启新的 Agent 会话，并说「把 dashboard.html 发布到 Kiosk，把分享链接发给我」。",
    "docs.quickstart": "快速开始",
    "docs.selfHost": "自托管部署",
    "docs.mcp": "接入 MCP",
    "docs.contents": "本页目录",
    "docs.install": "使用 npm 安装命令行工具。安装程序会下载适合当前系统的原生二进制。",
    "docs.publish": "登录后发布一个自包含 HTML 文件，命令行会输出分享链接。发布的页面默认仅组织内可见。",
    "docs.deploy": "克隆仓库并复制环境变量示例。启动 Docker Compose 前，在复制的文件中设置 APP_ORIGIN、SERVE_ORIGIN、POSTGRES_PASSWORD 和 MASTER_KEY。",
    "docs.origins": "生产环境下，控制台和裸 HTML 托管应使用两个独立可注册的 HTTPS 域名。访问 APP_ORIGIN 下的 /setup 创建管理员账号和工作区。",
    "docs.deploymentReference": "在 GitHub 查看部署参考 →",
    "docs.mcpSetup": "在控制台创建 API 令牌。按 MCP 客户端的格式调整以下配置，并替换示例令牌。自托管时使用自己的 APP_ORIGIN 并加上 /mcp。",
    "docs.apiReference": "在 GitHub 查看 API 与 MCP 契约 →",
    "docs.start": "编辑 .env 后启动服务。",
    "page.title": "Kiosk — 面向 AI 编码工作流的自包含 HTML 发布",
    "page.description": "通过 Go 单二进制服务端和命令行工具，将 AI 生成的单页 HTML 发布为可分享、支持组织权限控制的链接，并提供零外联 CSP 隔离、多后端存储和原生 MCP。",
    "page.socialTitle": "Kiosk — 发布 AI 生成的 HTML，默认隔绝外部网络",
    "page.socialDescription": "面向 Claude Code、Codex 和 Cursor 的开源 Go HTML 发布平台，提供双源隔离、无框架单页应用、组织模板和原生 MCP。",
    "nav.primary": "主导航",
    "nav.language": "语言",
    "preview.sandbox": "沙箱",
    "preview.watermark": "ACME · 内部",
    "arch.serveDomain": "SERVE_ORIGIN · 隔离域名",
    "nav.features": "核心特性",
    "nav.security": "安全架构",
    "nav.mcp": "MCP 集成",
    "nav.console": "打开控制台",
    "hero.badge": "开源项目 · MIT 协议 · v2.0.1",
    "hero.title": "一键发布 AI 生成的 HTML，零外网沙盒隔离。",
    "hero.sub": "以单个静态 Go 二进制承载全栈服务，将 Claude Code、Codex、Cursor 生成的自包含 HTML 作品一键发布为组织内或公开可分享链接，内置双源隔离、整页防篡改水印与原生 MCP 协议。",
    "hero.ctaPrimary": "进入在线控制台",
    "hero.ctaGithub": "访问代码仓库",
    "hero.ctaSelfHost": "自托管部署指南",
    "preview.termLine1": "正在上传 42.8 KB 至 Acme 工作区（仅组织成员可见）...",
    "preview.termLine2": "发布成功",
    "preview.shellBadge1": "组织私有 · 签名令牌门",
    "preview.shellBadge2": "CSP: default-src 'none'",
    "preview.metric1": "服务端常驻内存",
    "preview.metric2": "前端静态包体积",
    "preview.metric3": "外部网络请求",
    "preview.metric4": "支持导出格式",
    "features.kicker": "核心能力",
    "features.title": "以 Go 全栈重构，回归轻量与可靠的自托管体验",
    "features.sub": "把本地对话里的仪表盘、分析报告与交互原型安全地分享给团队与客户，彻底阻断跨站脚本、凭证窃取与臃肿运行时负担。",
    "f1.title": "双源隔离与零外网 CSP",
    "f1.desc": "控制台会话通过 __Host- Cookie 严格锁死在 APP_ORIGIN；用户 HTML 在独立 SERVE_ORIGIN 的沙盒 iframe 中运行，阻断一切外部网络请求。",
    "f2.title": "Go 单二进制服务端与命令行",
    "f2.desc": "kioskd 将 33 KB 零框架前端与数据库迁移内嵌为单一静态可执行文件；kiosk 命令行覆盖 macOS、Linux 与 Windows 原生预编译包。",
    "f3.title": "无状态 MCP 与 OpenAPI 3.0.3",
    "f3.desc": "通过无状态 POST /mcp 端点直连 Claude Desktop、Claude Code、Cursor 与 Codex，全端共享唯一冻结的 OpenAPI 3.0.3 契约。",
    "f4.title": "组织模板库与整页动态水印",
    "f4.desc": "支持多版本 HTML 样式模板管理与一键回滚，提供组织品牌色定制及防篡改斜向整页水印，在网页浏览与导出中同步生效。",
    "f5.title": "多后端加密存储与管理回收站",
    "f5.desc": "在线配置本地磁盘、S3、Cloudflare R2、MinIO 或 Vercel Blob，内置 AES-256-GCM 密钥落盘加密、存量在线迁移与软删除恢复。",
    "f6.title": "按需启用的断网渲染服务",
    "f6.desc": "Go 服务端原生零依赖导出 Markdown 与自包含 HTML；需要高清 PDF、PNG 与 JPEG 时，仅需开启隔离的 Playwright 渲染容器。",
    "arch.kicker": "安全架构",
    "arch.title": "默认开启纵深隔离边界",
    "arch.sub": "任意用户或 AI 生成的 HTML 永远不会与工作区控制台共享域名、Cookie 存储或外部网络通道。",
    "arch.appTitle": "控制台、API 与品牌预览外壳",
    "arch.app1": "内嵌零框架前端控制台、OIDC 与密码认证及多组织权限控制",
    "arch.app2": "__Host- 会话 Cookie 严格绑定于 APP_ORIGIN",
    "arch.app3": "OpenAPI 3.0.3 接口、无状态 /mcp 服务与 /v/{id} 品牌预览外壳",
    "arch.app4": "为组织私有页面实时签发短效 HMAC 访问令牌",
    "arch.bridge": "沙盒 iframe + HMAC 签名门",
    "arch.serveTitle": "无状态零外网内容域",
    "arch.serve1": "独立来源域名，零 Cookie、零持久化存储、完全无状态",
    "arch.serve2": "严格 CSP：default-src 'none'; connect-src 'none'; form-action 'none'",
    "arch.serve3": "校验短效签名令牌通过后才返回组织私有 HTML 内容",
    "arch.serve4": "与主站登录凭证、API 令牌及系统运维接口彻底隔离",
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
