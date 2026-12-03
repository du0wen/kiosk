import { getLocale, setLocale, t, type Locale } from "./i18n.ts";
import { navigate } from "./router.ts";

export type Child = Node | string | number | boolean | null | undefined;

export interface Attrs {
  className?: string;
  id?: string;
  href?: string;
  type?: string;
  name?: string;
  value?: string;
  placeholder?: string;
  required?: boolean;
  disabled?: boolean;
  checked?: boolean;
  selected?: boolean;
  min?: string | number;
  max?: string | number;
  rows?: number;
  target?: string;
  rel?: string;
  title?: string;
  role?: string;
  ariaLabel?: string;
  onClick?: (e: MouseEvent) => void;
  onSubmit?: (e: SubmitEvent) => void;
  onChange?: (e: Event) => void;
  onInput?: (e: Event) => void;
}

export function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  attrs?: Attrs | null,
  ...children: Array<Child | Child[]>
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  if (attrs) {
    if (attrs.className) node.className = attrs.className;
    if (attrs.id) node.id = attrs.id;
    if (attrs.href !== undefined && "href" in node) {
      node.setAttribute("href", attrs.href);
      if (attrs.href.startsWith("/") && !attrs.target) {
        node.addEventListener("click", (e) => {
          const me = e as MouseEvent;
          if (me.metaKey || me.ctrlKey || me.shiftKey || me.altKey || me.button !== 0) return;
          e.preventDefault();
          navigate(attrs.href!);
        });
      }
    }
    if (attrs.type) node.setAttribute("type", attrs.type);
    if (attrs.name) node.setAttribute("name", attrs.name);
    if (attrs.value !== undefined) (node as unknown as HTMLInputElement).value = attrs.value;
    if (attrs.placeholder) node.setAttribute("placeholder", attrs.placeholder);
    if (attrs.required) (node as unknown as HTMLInputElement).required = true;
    if (attrs.disabled) (node as unknown as HTMLInputElement).disabled = true;
    if (attrs.checked !== undefined) (node as unknown as HTMLInputElement).checked = attrs.checked;
    if (attrs.selected) (node as unknown as HTMLOptionElement).selected = true;
    if (attrs.min !== undefined) node.setAttribute("min", String(attrs.min));
    if (attrs.max !== undefined) node.setAttribute("max", String(attrs.max));
    if (attrs.rows !== undefined) node.setAttribute("rows", String(attrs.rows));
    if (attrs.target) node.setAttribute("target", attrs.target);
    if (attrs.rel) node.setAttribute("rel", attrs.rel);
    if (attrs.title) node.setAttribute("title", attrs.title);
    if (attrs.role) node.setAttribute("role", attrs.role);
    if (attrs.ariaLabel) node.setAttribute("aria-label", attrs.ariaLabel);
    if (attrs.onClick) node.addEventListener("click", attrs.onClick as EventListener);
    if (attrs.onSubmit) node.addEventListener("submit", attrs.onSubmit as EventListener);
    if (attrs.onChange) node.addEventListener("change", attrs.onChange);
    if (attrs.onInput) node.addEventListener("input", attrs.onInput);
  }

  for (const item of children.flat()) {
    if (item === null || item === undefined || item === false || item === true) continue;
    if (item instanceof Node) {
      node.appendChild(item);
    } else {
      node.appendChild(document.createTextNode(String(item)));
    }
  }
  return node;
}

export type IconName =
  | "pages"
  | "users"
  | "user"
  | "settings"
  | "shield"
  | "plus"
  | "copy"
  | "more"
  | "external"
  | "logout"
  | "chevronDown"
  | "check"
  | "globe"
  | "menu"
  | "sidebar"
  | "close"
  | "terminal"
  | "edit"
  | "download"
  | "lock";

const iconPaths: Record<IconName, string[]> = {
  pages: ["M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z", "M14 2v6h6", "M8 13h8", "M8 17h5"],
  users: ["M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2", "M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8z", "M22 21v-2a4 4 0 0 0-3-3.87", "M16 3.13a4 4 0 0 1 0 7.75"],
  user: ["M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2", "M12 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8z"],
  settings: ["M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z", "M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33h.09a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82v.09a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"],
  shield: ["M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"],
  plus: ["M12 5v14", "M5 12h14"],
  copy: ["M9 9h10v11H9z", "M5 15H4a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v1"],
  more: ["M5 12h.01", "M12 12h.01", "M19 12h.01"],
  external: ["M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6", "M15 3h6v6", "M10 14L21 3"],
  logout: ["M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4", "M16 17l5-5-5-5", "M21 12H9"],
  chevronDown: ["M6 9l6 6 6-6"],
  check: ["M20 6L9 17l-5-5"],
  globe: [
    "M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20z",
    "M2 12h20",
    "M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z",
  ],
  menu: ["M4 7h16", "M4 12h16", "M4 17h16"],
  sidebar: ["M3 4h18a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z", "M9 4v16"],
  close: ["M18 6L6 18", "M6 6l12 12"],
  terminal: ["M4 17l6-5-6-5", "M12 19h8"],
  edit: ["M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7", "M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"],
  download: ["M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4", "M7 10l5 5 5-5", "M12 15V3"],
  lock: ["M19 11H5a2 2 0 0 0-2 2v7a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7a2 2 0 0 0-2-2z", "M7 11V7a5 5 0 0 1 10 0v4"],
};

export function icon(name: IconName): SVGSVGElement {
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg");
  svg.setAttribute("width", "15");
  svg.setAttribute("height", "15");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("fill", "none");
  svg.setAttribute("stroke", "currentColor");
  svg.setAttribute("stroke-width", "1.75");
  svg.setAttribute("stroke-linecap", "round");
  svg.setAttribute("stroke-linejoin", "round");
  svg.setAttribute("aria-hidden", "true");
  if (name === "more") {
    for (const cx of ["5", "12", "19"]) {
      const c = document.createElementNS(ns, "circle");
      c.setAttribute("cx", cx);
      c.setAttribute("cy", "12");
      c.setAttribute("r", "1.75");
      c.setAttribute("fill", "currentColor");
      c.setAttribute("stroke", "none");
      svg.appendChild(c);
    }
    return svg;
  }
  for (const d of iconPaths[name]) {
    const p = document.createElementNS(ns, "path");
    p.setAttribute("d", d);
    svg.appendChild(p);
  }
  return svg;
}

let activePopoverCleanup: (() => void) | null = null;

export interface SelectOption {
  value: string;
  label: string;
  dividerBefore?: boolean;
  iconName?: IconName;
  isAction?: boolean;
}

export interface SelectBoxOptions {
  className?: string;
  size?: "md" | "sm";
  disabled?: boolean;
  prefixIcon?: IconName;
  align?: "left" | "right";
  ariaLabel?: string;
  onChange?: (value: string) => void;
}

export interface SelectBoxControl {
  root: HTMLElement;
  getValue: () => string;
  setValue: (value: string) => void;
}

export function selectBox(
  options: SelectOption[],
  initialValue: string,
  opts?: SelectBoxOptions,
): SelectBoxControl {
  let current = initialValue;
  const findLabel = (val: string) => options.find((o) => o.value === val)?.label ?? options[0]?.label ?? "";

  const labelSpan = el("span", { className: "select-label-text" }, findLabel(current));
  const valueGroup = el(
    "span",
    { className: "select-value" },
    opts?.prefixIcon ? icon(opts.prefixIcon) : null,
    labelSpan,
  );
  const chevronWrap = el("span", { className: "select-chevron" }, icon("chevronDown"));

  const cls = ["select-wrap", opts?.size === "sm" ? "select-sm" : "", opts?.className ?? ""].filter(Boolean).join(" ");
  const wrap = el("div", { className: cls });

  const trigger = el(
    "button",
    {
      type: "button",
      className: "select-trigger",
      disabled: opts?.disabled,
      title: findLabel(current),
      role: "combobox",
      ariaLabel: opts?.ariaLabel,
      onClick: (e) => {
        e.stopPropagation();
        if (opts?.disabled) return;
        if (wrap.classList.contains("is-open")) {
          activePopoverCleanup?.();
          return;
        }
        activePopoverCleanup?.();

        const pop = el(
          "div",
          {
            className: `select-popover ${opts?.align === "right" ? "select-popover-right" : ""}`,
            role: "listbox",
          },
        );

        const optionButtons: HTMLButtonElement[] = [];
        for (const opt of options) {
          if (opt.dividerBefore) {
            pop.appendChild(el("div", { className: "select-divider" }));
          }
          const selected = !opt.isAction && opt.value === current;
          const btn = el(
            "button",
            {
              type: "button",
              role: "option",
              className: `select-option ${selected ? "is-selected" : ""} ${opt.isAction ? "select-option-action" : ""}`,
              onClick: (ev) => {
                ev.stopPropagation();
                if (!opt.isAction) {
                  current = opt.value;
                  labelSpan.textContent = opt.label;
                  trigger.title = opt.label;
                }
                activePopoverCleanup?.();
                opts?.onChange?.(opt.value);
              },
            },
            el(
              "span",
              { className: "select-option-label" },
              opt.iconName ? icon(opt.iconName) : null,
              opt.label,
            ),
            selected ? el("span", { className: "select-option-check" }, icon("check")) : null,
          );
          btn.setAttribute("aria-selected", selected ? "true" : "false");
          optionButtons.push(btn);
          pop.appendChild(btn);
        }

        wrap.classList.add("is-open");
        trigger.setAttribute("aria-expanded", "true");
        wrap.appendChild(pop);
        if (!opts?.align) {
          const boundRight = wrap.closest("dialog.modal")?.getBoundingClientRect().right ?? window.innerWidth;
          if (pop.getBoundingClientRect().right > boundRight - 8) {
            pop.classList.add("select-popover-right");
          }
        }

        const onKey = (ev: KeyboardEvent) => {
          if (ev.key === "Escape") {
            ev.preventDefault();
            close();
            trigger.focus();
            return;
          }
          if (ev.key === "ArrowDown" || ev.key === "ArrowUp") {
            ev.preventDefault();
            const idx = optionButtons.indexOf(document.activeElement as HTMLButtonElement);
            const delta = ev.key === "ArrowDown" ? 1 : -1;
            const nextIdx = idx < 0 ? 0 : (idx + delta + optionButtons.length) % optionButtons.length;
            optionButtons[nextIdx]?.focus();
          }
        };

        const close = () => {
          pop.remove();
          wrap.classList.remove("is-open");
          trigger.setAttribute("aria-expanded", "false");
          document.removeEventListener("click", close);
          document.removeEventListener("keydown", onKey);
          activePopoverCleanup = null;
        };

        activePopoverCleanup = close;
        document.addEventListener("keydown", onKey);
        window.setTimeout(() => document.addEventListener("click", close), 0);
      },
    },
    valueGroup,
    chevronWrap,
  );
  trigger.setAttribute("aria-expanded", "false");
  trigger.setAttribute("aria-haspopup", "listbox");
  wrap.appendChild(trigger);

  return {
    root: wrap,
    getValue: () => current,
    setValue: (val: string) => {
      current = val;
      const nextLabel = findLabel(val);
      labelSpan.textContent = nextLabel;
      trigger.title = nextLabel;
    },
  };
}

export function languageSelect(size: "sm" | "md" = "sm", align: "left" | "right" = "right"): HTMLElement {
  const sel = selectBox(
    [
      { value: "zh", label: t("lang.zh") },
      { value: "en", label: t("lang.en") },
    ],
    getLocale(),
    {
      size,
      align,
      prefixIcon: "globe",
      className: size === "sm" ? "select-lang-sm" : "select-lang-md",
      ariaLabel: t("settings.langTitle"),
      onChange: (next) => {
        const loc = (next === "en" ? "en" : "zh") as Locale;
        if (loc === getLocale()) return;
        setLocale(loc);
        toast(t("settings.langSwitched"), "info");
      },
    },
  );
  return sel.root;
}

export function toggleSwitch(checked: boolean, disabled: boolean, onChange?: (next: boolean) => void): {
  root: HTMLLabelElement;
  input: HTMLInputElement;
} {
  const input = el("input", {
    type: "checkbox",
    checked,
    disabled,
    onChange: () => onChange?.(input.checked),
  });
  const root = el("label", { className: "switch" }, input, el("span", { className: "switch-track" }));
  return { root, input };
}

export function settingRow(title: string, desc: string, control: Node): HTMLElement {
  return el(
    "div",
    { className: "setting-row" },
    el("div", { className: "setting-copy" }, el("strong", null, title), el("span", null, desc)),
    control,
  );
}

export function segmentedTabs(items: Array<[string, string, string]>, activeKey: string): HTMLElement {
  return el(
    "nav",
    { className: "segmented-tabs" },
    ...items.map(([key, label, href]) =>
      el("a", { className: `segmented-tab ${activeKey === key ? "active" : ""}`, href }, label),
    ),
  );
}

export function quotaMeter(label: string, valueText: string, ratio: number): HTMLElement {
  const fill = el("div", { className: "quota-fill" });
  const pct = Math.min(100, Math.max(2, Math.round(ratio * 100)));
  fill.style.width = `${pct}%`;
  return el(
    "div",
    { className: "quota-item" },
    el("div", { className: "quota-head" }, el("span", null, label), el("strong", null, valueText)),
    el("div", { className: "quota-bar" }, fill),
  );
}

export function brandHeaderPreview(brandName: string, pageTitle: string, accentHex: string): {
  root: HTMLElement;
  setColor: (hex: string) => void;
} {
  const dot = el("span", { className: "brand-dot" });
  dot.style.background = accentHex || "#c96442";
  const root = el(
    "div",
    { className: "preview-shell" },
    el(
      "div",
      { className: "preview-bar" },
      el("span", { className: "preview-brand" }, dot, `${brandName} · ${pageTitle}`),
      el("span", { className: "cell-muted" }, "Kiosk"),
    ),
  );
  return {
    root,
    setColor: (hex: string) => {
      dot.style.background = hex || "#c96442";
    },
  };
}

export interface MenuAction {
  label: string;
  href?: string;
  external?: boolean;
  danger?: boolean;
  onSelect?: () => void;
}

export function tableCard(tableEl: HTMLTableElement): HTMLElement {
  return el("div", { className: "table-card" }, el("div", { className: "table-scroll" }, tableEl));
}

export function actionMenu(actions: MenuAction[]): HTMLElement {
  const wrap = el("div", { className: "menu-wrap" });
  const trigger = el(
    "button",
    {
      type: "button",
      className: "btn btn-ghost btn-sm btn-icon menu-trigger",
      ariaLabel: t("common.actions"),
      onClick: (e) => {
        e.stopPropagation();
        if (wrap.classList.contains("is-open")) {
          activePopoverCleanup?.();
          return;
        }
        activePopoverCleanup?.();
        const pop = el(
          "div",
          { className: "menu-popover menu-popover-fixed" },
          ...actions.map((act) => {
            if (act.href) {
              return el(
                "a",
                {
                  className: "menu-item",
                  href: act.href,
                  target: act.external ? "_blank" : undefined,
                  rel: act.external ? "noopener" : undefined,
                  onClick: () => activePopoverCleanup?.(),
                },
                act.label,
              );
            }
            return el(
              "button",
              {
                type: "button",
                className: `menu-item ${act.danger ? "menu-item-danger" : ""}`,
                onClick: () => {
                  activePopoverCleanup?.();
                  act.onSelect?.();
                },
              },
              act.label,
            );
          }),
        );
        document.body.appendChild(pop);
        wrap.classList.add("is-open");

        const rect = trigger.getBoundingClientRect();
        const popRect = pop.getBoundingClientRect();
        const rightGap = Math.max(8, window.innerWidth - rect.right);
        pop.style.right = `${rightGap}px`;
        if (rect.bottom + 6 + popRect.height > window.innerHeight && rect.top > popRect.height + 12) {
          pop.style.top = `${Math.max(8, rect.top - popRect.height - 4)}px`;
        } else {
          pop.style.top = `${rect.bottom + 4}px`;
        }

        const onKey = (ev: KeyboardEvent) => {
          if (ev.key === "Escape") close();
        };
        const close = () => {
          pop.remove();
          wrap.classList.remove("is-open");
          document.removeEventListener("click", close);
          document.removeEventListener("keydown", onKey);
          window.removeEventListener("scroll", close, true);
          window.removeEventListener("resize", close);
          activePopoverCleanup = null;
        };
        activePopoverCleanup = close;
        document.addEventListener("keydown", onKey);
        window.addEventListener("scroll", close, true);
        window.addEventListener("resize", close);
        window.setTimeout(() => document.addEventListener("click", close), 0);
      },
    },
    icon("more"),
  );
  trigger.setAttribute("aria-haspopup", "menu");
  wrap.appendChild(trigger);
  return wrap;
}

export function emptyState(iconName: IconName, title: string, desc: string, action?: Node): HTMLElement {
  return el(
    "div",
    { className: "empty-state" },
    el("div", { className: "empty-icon" }, icon(iconName)),
    el("h3", null, title),
    el("p", null, desc),
    action ?? null,
  );
}

export function toast(message: string, tone: "info" | "error" | "success" = "info"): void {
  const root = document.getElementById("toast-root");
  if (!root) return;
  const item = el("div", { className: `toast toast-${tone}` }, message);
  root.appendChild(item);
  window.setTimeout(() => item.remove(), 3500);
}

export async function finishAnimations(element: HTMLElement): Promise<void> {
  await Promise.allSettled(element.getAnimations().map((animation) => animation.finished));
}

export function openModal(
  title: string,
  content: HTMLElement,
  options?: { animated?: boolean; canDismiss?: () => boolean },
): () => Promise<void> {
  activePopoverCleanup?.();
  const dialog = el("dialog", { className: options?.animated ? "modal modal-animated" : "modal", ariaLabel: title });
  let closing = false;
  const close = async () => {
    if (closing) return;
    closing = true;
    activePopoverCleanup?.();
    if (options?.animated) {
      dialog.inert = true;
      dialog.classList.add("is-closing");
      await finishAnimations(dialog);
    }
    dialog.close();
    dialog.remove();
  };
  const dismiss = () => {
    if (options?.canDismiss?.() !== false) void close();
  };
  const header = el(
    "div",
    { className: "modal-header" },
    el("h3", null, title),
    el("button", { type: "button", className: "btn btn-ghost btn-sm btn-icon", ariaLabel: t("common.close"), onClick: dismiss }, "✕"),
  );
  dialog.append(header, el("div", { className: "modal-body" }, content));
  dialog.addEventListener("cancel", (e) => {
    e.preventDefault();
    dismiss();
  });
  dialog.addEventListener("click", (e) => {
    if (e.target === dialog) dismiss();
  });
  document.body.appendChild(dialog);
  dialog.showModal();
  return close;
}
