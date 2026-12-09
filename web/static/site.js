(function () {
  "use strict";

  let config = readConfig();
  let toastTimer;
  let localeRequest;
  let localeSequence = 0;
  let dashboard = null;
  const tokenMask = "••••••••••••••••••••••••";
  const metadataSelector = 'meta[name="description"],meta[name="robots"],meta[property^="og:"],meta[name^="twitter:"],link[rel="canonical"],link[rel="alternate"][hreflang],script[type="application/ld+json"]';

  function readConfig() {
    const element = document.querySelector('#site-root > script#site-config[type="application/json"]');
    if (!element) return {locale: document.documentElement.lang || "en", labels: {}};
    try { return JSON.parse(element.textContent); }
    catch (_) { return {locale: document.documentElement.lang || "en", labels: {}}; }
  }

  function text(key) {
    const labels = config.labels || {};
    if (Object.prototype.hasOwnProperty.call(labels, key)) return labels[key];
    if ((config.locale || "en") === "en") return key;
    throw new Error("Missing UI translation: " + key);
  }

  function localPath(path) {
    return (config.locale && config.locale !== "en" ? "/" + config.locale : "") + path;
  }

  function toast(message) {
    let element = document.querySelector('body > #toast[role="status"]');
    if (!element) {
      element = document.createElement("div");
      element.id = "toast";
      element.className = "toast";
      element.setAttribute("role", "status");
      element.setAttribute("aria-live", "polite");
      document.body.appendChild(element);
    }
    element.textContent = message;
    element.classList.add("visible");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(function () { element.classList.remove("visible"); }, 3500);
  }

  function closeLanguages(restoreFocus) {
    const menu = document.getElementById("language-menu");
    const trigger = document.getElementById("language-trigger");
    if (!menu || menu.hidden) return;
    menu.hidden = true;
    trigger?.setAttribute("aria-expanded", "false");
    menu.querySelectorAll("[data-language-link]").forEach(item => { item.tabIndex = -1; });
    if (restoreFocus) trigger?.focus({preventScroll: true});
  }

  function connectionDropdown() {
    return document.querySelector("#site-root > .site-header #connection-dropdown");
  }

  function closeConnections(restoreFocus) {
    const dropdown = connectionDropdown();
    if (!dropdown?.open) return;
    dropdown.open = false;
    if (restoreFocus) dropdown.querySelector("summary")?.focus({preventScroll: true});
  }

  function closeSiteNavigation(restoreFocus) {
    const header = document.querySelector("#site-root > .site-header");
    const nav = header?.querySelector("#site-nav");
    const trigger = header?.querySelector('[data-action="menu"]');
    if (!nav?.classList.contains("open")) return;
    closeConnections(false);
    nav.classList.remove("open");
    trigger?.setAttribute("aria-expanded", "false");
    if (restoreFocus) trigger?.focus({preventScroll: true});
  }

  function focusLanguage(target) {
    const menu = document.getElementById("language-menu");
    if (!menu || !target) return;
    menu.querySelectorAll("[data-language-link]").forEach(item => { item.tabIndex = item === target ? 0 : -1; });
    target.focus({preventScroll: true});
    if (target.offsetTop < menu.scrollTop) menu.scrollTop = target.offsetTop;
    else if (target.offsetTop + target.offsetHeight > menu.scrollTop + menu.clientHeight) {
      menu.scrollTop = target.offsetTop + target.offsetHeight - menu.clientHeight;
    }
  }

  function openLanguages(position) {
    const menu = document.getElementById("language-menu");
    const trigger = document.getElementById("language-trigger");
    if (!menu || !trigger) return;
    closeConnections(false);
    closeSiteNavigation(false);
    menu.hidden = false;
    trigger.setAttribute("aria-expanded", "true");
    const items = Array.from(menu.querySelectorAll("[data-language-link]"));
    const target = position === "first" ? items[0] : position === "last" ? items[items.length - 1] : menu.querySelector('[aria-checked="true"]') || items[0];
    focusLanguage(target);
  }

  function hideToken() {
    if (!dashboard) return;
    dashboard.visibleToken = "";
    const output = dashboard.root.querySelector("#account-token");
    const trigger = dashboard.root.querySelector("#toggle-token");
    if (output) output.textContent = tokenMask;
    if (trigger) {
      trigger.setAttribute("aria-expanded", "false");
      trigger.textContent = text("Show token");
    }
  }

  function captureView() {
    return {
      code: document.getElementById("user-code")?.value,
      exampleUpdated: document.getElementById("document-example")?.dataset.updated === "true",
      exampleView: document.querySelector('[data-demo-view][aria-selected="true"]')?.dataset.demoView,
      readerDark: !!document.querySelector(".reader-dark,.reader-paper.dark"),
      scrollY: window.scrollY
    };
  }

  async function loadLanguage(href, options) {
    const target = new URL(href, location.href);
    if (target.origin !== location.origin) { location.assign(target.href); return; }
    const settings = options || {};
    const view = captureView();
    const sequence = ++localeSequence;
    localeRequest?.abort();
    localeRequest = new AbortController();
    hideToken();
    dashboard?.controller.abort();
    document.documentElement.classList.add("site-busy");
    try {
      const response = await fetch(target.href, {credentials: "same-origin", cache: "no-store", headers: {Accept: "text/html"}, signal: localeRequest.signal});
      if (!response.ok || !response.headers.get("Content-Type")?.includes("text/html")) throw new Error("Locale navigation failed");
      const incoming = new DOMParser().parseFromString(await response.text(), "text/html");
      const nextRoot = incoming.getElementById("site-root");
      const currentRoot = document.getElementById("site-root");
      if (!nextRoot || !currentRoot || sequence !== localeSequence) throw new Error("Locale page unavailable");
      const previousConfig = document.querySelector('#site-root > script#site-config[type="application/json"]');
      if (previousConfig && !currentRoot.contains(previousConfig)) previousConfig.remove();
      currentRoot.replaceWith(document.importNode(nextRoot, true));
      if (!document.querySelector('#site-root > script#site-config[type="application/json"]') && incoming.querySelector('#site-root > script#site-config[type="application/json"]')) {
        document.getElementById("site-root").appendChild(document.importNode(incoming.querySelector('#site-root > script#site-config[type="application/json"]'), true));
      }
      document.querySelectorAll(metadataSelector).forEach(element => { element.remove(); });
      incoming.querySelectorAll(metadataSelector).forEach(element => { document.head.appendChild(document.importNode(element, true)); });
      document.documentElement.lang = incoming.documentElement.lang;
      document.title = incoming.title;
      config = readConfig();
      if (view.code !== undefined && document.getElementById("user-code")) document.getElementById("user-code").value = view.code;
      initializePage();
      if (view.exampleUpdated) updateExample(true);
      if (view.exampleView) selectExampleView(view.exampleView, false);
      if (view.readerDark) readerTheme(true);
      if (settings.history !== false) history.pushState({fastmdLocale: true}, "", target.href);
      window.scrollTo({top: view.scrollY, behavior: "instant"});
      document.getElementById("language-trigger")?.focus({preventScroll: true});
    } catch (error) {
      if (error.name !== "AbortError" && sequence === localeSequence) {
        if (settings.history === false) location.reload();
        else location.assign(target.href);
      }
    } finally {
      if (sequence === localeSequence) document.documentElement.classList.remove("site-busy");
    }
  }

  async function copyText(value, successKey, secret) {
    if (!value) return false;
    try {
      if (!navigator.clipboard?.writeText) throw new Error("Clipboard unavailable");
      await navigator.clipboard.writeText(value);
    } catch (_) {
      const field = document.createElement("textarea");
      field.value = value;
      field.setAttribute("readonly", "");
      field.style.cssText = "position:fixed;left:-10000px;top:0";
      document.body.appendChild(field);
      field.select();
      let copied = false;
      try { copied = document.execCommand("copy"); } catch (_) { /* fall through */ }
      field.value = "";
      field.remove();
      if (!copied) {
        if (!secret) showCopyFallback(value);
        toast(text("Could not copy. Select the text and copy it manually."));
        return false;
      }
    }
    toast(text(successKey || "Copied."));
    return true;
  }

  function showCopyFallback(value) {
    let dialog = document.querySelector("body > dialog#site-copy-dialog[data-site-copy]");
    if (!dialog) {
      dialog = document.createElement("dialog");
      dialog.id = "site-copy-dialog";
      dialog.dataset.siteCopy = "";
      dialog.setAttribute("aria-labelledby", "site-copy-title");
      const bar = document.createElement("div"); bar.className = "dialog-bar";
      const title = document.createElement("h2"); title.id = "site-copy-title";
      const close = document.createElement("button"); close.type = "button"; close.className = "dialog-close";
      close.dataset.action = "close-copy";
      bar.append(title, close);
      const body = document.createElement("div"); body.className = "dialog-body";
      const field = document.createElement("textarea"); field.className = "copy-fallback"; field.readOnly = true;
      body.appendChild(field); dialog.append(bar, body); document.body.appendChild(dialog);
      dialog.addEventListener("close", function () { field.value = ""; });
    }
    dialog.querySelector("h2").textContent = text("Copy text manually");
    dialog.querySelector("button").textContent = text("Close");
    const field = dialog.querySelector("textarea");
    field.setAttribute("aria-label", text("Copy text manually")); field.value = value;
    dialog.showModal(); field.focus(); field.select();
  }

  function sourceMarkdown() {
    const source = document.querySelector('#site-root > script#document-source[type="application/json"]');
    if (!source) return "";
    try {
      const data = JSON.parse(source.textContent);
      return typeof data === "string" ? data : data.content || "";
    } catch (_) { return source.textContent; }
  }

  function readableURL() {
    const url = new URL(location.href);
    url.searchParams.delete("format");
    if (url.pathname.endsWith(".md")) url.pathname = url.pathname.slice(0, -3);
    url.hash = "";
    return url.href;
  }

  function readerTheme(dark) {
    const paper = document.querySelector("#main > .reader-paper,#main > .doc-page > .doc-content");
    if (!paper) return;
    const enabled = dark === undefined ? !paper.classList.contains("reader-dark") : dark;
    paper.classList.toggle("reader-dark", enabled);
    document.querySelectorAll('[data-action="reader-theme"]').forEach(button => {
      button.setAttribute("aria-pressed", String(enabled));
      button.textContent = text(enabled ? "Light reading" : "Dark reading");
    });
  }

  function selectExampleView(view, focus) {
    const raw = view === "raw";
    document.querySelectorAll("[data-demo-view]").forEach(button => {
      const selected = button.dataset.demoView === view;
      button.setAttribute("aria-selected", String(selected));
      button.tabIndex = selected ? 0 : -1;
      if (selected && focus) button.focus({preventScroll: true});
    });
    const page = document.getElementById("demo-page-panel"), source = document.getElementById("demo-raw-panel");
    if (page) page.hidden = raw;
    if (source) source.hidden = !raw;
  }

  function updateExample(force) {
    const example = document.getElementById("document-example");
    const sample = config.homeSample;
    if (!example || !sample) return;
    const updated = force === undefined ? example.dataset.updated !== "true" : force;
    example.dataset.updated = String(updated);
    const raw = document.querySelector("#demo-raw-panel pre");
    const page = document.querySelector("#demo-page-panel .markdown-content");
    if (raw) raw.textContent = updated ? sample.updated : sample.initial;
    if (page && sample.initialHTML && sample.updatedHTML) page.innerHTML = updated ? sample.updatedHTML : sample.initialHTML;
    const button = example.querySelector('[data-action="update-example"]');
    if (button) button.textContent = text(updated ? "Reset example" : "Try an update, keep the link");
    const label = example.querySelector(".demo-footer>span");
    if (label) label.textContent = text("Sample ID: demo01") + (updated ? " · " + text("Updated locally") : "");
  }

  function status(message, session) {
    if (session && dashboard !== session) return;
    const element = document.getElementById("account-status");
    if (element) element.textContent = message;
  }

  function apiFailure(data, response) {
    const keys = {AUTH_REQUIRED: "Authentication failed", FORBIDDEN: "Authentication failed", NOT_FOUND: "Document unavailable or update denied", INVALID_CONTENT: "Empty content", CONTENT_TOO_LARGE: "Request too large"};
    const key = keys[data.code] || (response.status === 401 || response.status === 403 ? "Authentication failed" : "Request failed");
    return new Error(text(key));
  }

  async function api(path, method, payload, session) {
    if (!session || session !== dashboard) throw new DOMException("Stale account page", "AbortError");
    const verb = method || "GET", headers = {Accept: "application/json"};
    if (verb !== "GET") headers["X-CSRF-Token"] = session.csrf;
    if (payload !== undefined) headers["Content-Type"] = "application/json";
    let response, data;
    try {
      response = await fetch(path, {method: verb, credentials: "same-origin", cache: "no-store", headers, signal: session.controller.signal, body: payload === undefined ? undefined : JSON.stringify(payload)});
      data = await response.json();
    } catch (error) {
      if (error.name === "AbortError") throw error;
      throw new Error(text("Request failed"));
    }
    if (!response.ok) {
      if (response.status === 401) {
        const login = new URL(config.loginURL || localPath("/login/"), location.origin);
        login.searchParams.set("next", location.pathname + location.search);
        location.assign(login.href);
      }
      throw apiFailure(data, response);
    }
    return data;
  }

  function actionButton(labelKey, action, id, danger) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "text-link" + (danger ? " danger-link" : "");
    button.textContent = text(labelKey); button.dataset.accountAction = action;
    if (id) button.dataset.id = id;
    return button;
  }

  function documentURL(doc) {
    const url = new URL(doc.url || "/" + encodeURIComponent(doc.id) + ".md", config.baseURL || location.origin);
    if (url.pathname.endsWith(".md")) url.pathname = url.pathname.slice(0, -3);
    if (config.locale && config.locale !== "en") url.searchParams.set("lang", config.locale);
    return url.href;
  }

  async function loadDocuments(reset, session) {
    const target = document.getElementById("account-documents");
    if (!target) return;
    if (reset) { session.cursor = ""; target.replaceChildren(); }
    const data = await api("/v1/docs?limit=20&cursor=" + encodeURIComponent(session.cursor), "GET", undefined, session);
    if (dashboard !== session) return;
    for (const doc of data.documents || []) {
      const article = document.createElement("article"); article.className = "document-row dashboard-doc";
      const title = document.createElement("a"); title.href = documentURL(doc); title.textContent = doc.title || doc.id;
      const metadata = document.createElement("p"); metadata.className = "document-meta";
      if (doc.created_at) {
        const locale = config.locale === "zh-tw" ? "zh-TW" : config.locale || "en";
        metadata.textContent = new Intl.DateTimeFormat(locale, {dateStyle: "medium", timeZone: "UTC"}).format(new Date(doc.created_at * 1000)) + " · " + doc.id;
      } else metadata.textContent = doc.id;
      const open = document.createElement("a"); open.href = documentURL(doc); open.className = "text-link"; open.textContent = text("Open page");
      const actions = document.createElement("div"); actions.className = "document-actions";
      const copy = actionButton("Copy page link", "copy-document", doc.id);
      copy.dataset.url = documentURL(doc);
      const raw = document.createElement("a"); raw.href = doc.url; raw.className = "text-link"; raw.textContent = text("View Markdown");
      actions.append(open, copy, raw, actionButton("Delete document", "delete-document", doc.id, true));
      article.append(title, metadata, actions); target.appendChild(article);
    }
    session.cursor = data.next_cursor || "";
    const more = document.getElementById("account-more"); if (more) more.hidden = !session.cursor;
    if (!target.childElementCount) {
      const empty = document.createElement("div"); empty.className = "empty-state";
      const title = document.createElement("h2"); title.textContent = text("Publish your first document");
      const message = document.createElement("p"); message.textContent = text("Connect through MCP, CLI, or API. Documents you publish will appear here.");
      const link = document.createElement("a"); link.className = "btn btn-primary"; link.href = config.connectURL || localPath("/connect/"); link.textContent = text("Choose a free connection method");
      empty.append(title, message, link); target.appendChild(empty);
    }
  }

  async function loadConnections(session) {
    const target = document.getElementById("account-connections");
    if (!target) return;
    const data = await api("/v1/connections", "GET", undefined, session);
    if (dashboard !== session) return;
    target.replaceChildren();
    for (const connection of data.connections || []) {
      const row = document.createElement("div"); row.className = "connection-row";
      const label = document.createElement("div");
      const name = document.createElement("h3"); name.textContent = connection.name || connection.id;
      const scopes = document.createElement("p"); scopes.textContent = connection.scopes + (connection.revoked_at ? " · " + text("Revoked") : "");
      label.append(name, scopes); row.appendChild(label);
      if (!connection.revoked_at) row.appendChild(actionButton("Disconnect", "disconnect", connection.id, false));
      target.appendChild(row);
    }
    if (!target.childElementCount) target.textContent = text("No connected MCP clients.");
  }

  async function refreshDashboard(session) {
    if (!session || session !== dashboard || session.pending) return;
    session.pending = true; status(text("Loading…"), session);
    try {
      const me = await api("/v1/auth/me", "GET", undefined, session);
      if (dashboard !== session) return;
      session.csrf = me.csrf_token;
      const identity = document.getElementById("account-email"); if (identity) identity.textContent = me.account.github_login || me.account.id;
      const usage = await api("/v1/usage", "GET", undefined, session);
      const usageElement = document.getElementById("account-usage"); if (usageElement) usageElement.textContent = text("Documents") + ": " + new Intl.NumberFormat(config.locale).format(usage.document_count);
      await Promise.all([loadDocuments(true, session), loadConnections(session)]);
      status("", session);
    } catch (error) { if (error.name !== "AbortError") status(error.message, session); }
    finally { session.pending = false; }
  }

  function initializePage() {
    dashboard?.controller.abort(); dashboard = null;
    document.querySelectorAll("time[datetime]").forEach(element => {
      const date = new Date(element.dateTime);
      if (Number.isNaN(date.getTime())) return;
      const locale = config.locale === "zh-tw" ? "zh-TW" : config.locale || "en";
      element.textContent = new Intl.DateTimeFormat(locale, {year: "numeric", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit", timeZone: "UTC", timeZoneName: "short"}).format(date);
    });
    const root = /^\/dashboard(?:\/|$)/.test(config.page || "") ? document.getElementById("account-dashboard") : null;
    if (root) {
      dashboard = {root, csrf: "", cursor: "", pending: false, visibleToken: "", controller: new AbortController()};
      const endpoint = document.getElementById("mcp-endpoint"); if (endpoint) endpoint.textContent = (config.baseURL || location.origin).replace(/\/$/, "") + "/mcp";
      hideToken(); refreshDashboard(dashboard);
    }
  }

  async function handleAccount(button) {
    const session = dashboard;
    if (!session) return;
    const action = button.dataset.accountAction || ({"account-refresh": "refresh", "account-more": "more", "account-logout": "logout", "toggle-token": "toggle-token", "copy-token": "copy-token"})[button.id];
    if (!action) return;
    button.disabled = true;
    try {
      if (action === "refresh") await refreshDashboard(session);
      else if (action === "more") await loadDocuments(false, session);
      else if (action === "logout") {
        hideToken(); await api("/v1/auth/logout", "POST", {}, session);
        location.assign(config.loginURL || localPath("/login/"));
      } else if (action === "copy-document") await copyText(button.dataset.url, "Page link copied.");
      else if (action === "delete-document") {
        if (!window.confirm(text("Delete this document?"))) return;
        await api("/v1/" + encodeURIComponent(button.dataset.id), "DELETE", undefined, session);
        await refreshDashboard(session);
      } else if (action === "disconnect") {
        if (!window.confirm(text("Disconnect this MCP client?"))) return;
        await api("/v1/connections/" + encodeURIComponent(button.dataset.id), "DELETE", undefined, session);
        await loadConnections(session);
      } else if (action === "toggle-token") {
        if (session.visibleToken) hideToken();
        else {
          const data = await api("/v1/account/token/reveal", "POST", {}, session);
          if (dashboard !== session) return;
          session.visibleToken = data.token;
          const output = document.getElementById("account-token"); if (output) output.textContent = data.token;
          button.textContent = text("Hide token"); button.setAttribute("aria-expanded", "true");
        }
      } else if (action === "copy-token") {
        const data = await api("/v1/account/token/reveal", "POST", {}, session);
        if (dashboard === session) await copyText(data.token, "Token copied.", true);
      }
    } catch (error) { if (error.name !== "AbortError") status(error.message, session); }
    finally { button.disabled = false; }
  }

  document.addEventListener("click", function (event) {
    if (!(event.target instanceof Element)) return;
    if (!event.target.closest(".language-switch")) closeLanguages(false);
    const connections = connectionDropdown();
    if (connections && !connections.contains(event.target)) closeConnections(false);
    const header = document.querySelector("#site-root > .site-header");
    if (header && !header.contains(event.target)) closeSiteNavigation(false);
    const language = event.target.closest("a[data-language-link]");
    if (language && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey && event.button === 0) {
      event.preventDefault(); closeLanguages(false); loadLanguage(language.href); return;
    }
    const account = event.target.closest("[data-account-action],#account-refresh,#account-more,#account-logout,#toggle-token,#copy-token");
    if (account instanceof HTMLButtonElement && dashboard?.root.contains(account)) { event.preventDefault(); handleAccount(account); return; }
    const copy = event.target.closest("[data-copy],[data-copy-text],[data-copy-target]");
    if (copy) {
      const target = copy.dataset.copyTarget || (copy.dataset.copy ? "code-" + copy.dataset.copy : "");
      const code = target ? document.getElementById(target) : copy.closest(".code-block")?.querySelector("pre,code");
      copyText(copy.dataset.copyText === undefined ? code?.textContent : copy.dataset.copyText, "Copied. Follow the guide to continue."); return;
    }
    const view = event.target.closest("[data-demo-view]");
    if (view) { selectExampleView(view.dataset.demoView, true); return; }
    const scroll = event.target.closest("[data-scroll]");
    if (scroll) {
      const target = document.getElementById(scroll.dataset.scroll);
      if (target) { event.preventDefault(); target.scrollIntoView({behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "instant" : "smooth", block: "start"}); }
      return;
    }
    const action = event.target.closest("[data-action]")?.dataset.action;
    if (action === "language") {
      if (document.getElementById("language-menu")?.hidden) openLanguages(); else closeLanguages(false);
    } else if (action === "menu") {
      const trigger = event.target.closest("[data-action]");
      const expanded = trigger.getAttribute("aria-expanded") !== "true";
      document.getElementById("site-nav")?.classList.toggle("open", expanded);
      trigger.setAttribute("aria-expanded", String(expanded));
    } else if (action === "update-example") updateExample();
    else if (action === "copy-document-link") copyText(readableURL(), "Page link copied.");
    else if (action === "copy-markdown" || event.target.closest("[data-copy-source]")) copyText(sourceMarkdown(), "Original Markdown copied.");
    else if (action === "reader-theme") readerTheme();
    else if (action === "reader-view") {
      const page = document.querySelector("[data-reader-page]"), source = document.querySelector("[data-reader-source]");
      if (page && source) {
        const raw = source.hidden; page.hidden = raw; source.hidden = !raw;
        const button = event.target.closest('[data-action="reader-view"]');
        button?.setAttribute("aria-pressed", String(raw));
        if (button) button.textContent = text(raw ? "Read page" : "View Markdown");
      }
      else if (config.rawURL) location.assign(config.rawURL);
    } else if (action === "close-copy") document.querySelector("body > dialog#site-copy-dialog[data-site-copy]")?.close();
  });

  document.addEventListener("keydown", function (event) {
    if (!(event.target instanceof Element)) return;
    const trigger = event.target.closest("#language-trigger");
    const item = event.target.closest("[data-language-link]");
    if (trigger && (event.key === "ArrowDown" || event.key === "ArrowUp")) {
      event.preventDefault(); openLanguages(event.key === "ArrowDown" ? "first" : "last"); return;
    }
    if (event.key === "Escape" && document.getElementById("language-menu") && !document.getElementById("language-menu").hidden) {
      event.preventDefault(); closeLanguages(true); return;
    }
    const connections = connectionDropdown();
    if (event.key === "Escape" && connections?.open) {
      event.preventDefault(); closeConnections(true); return;
    }
    if (event.key === "Escape" && document.querySelector("#site-root > .site-header #site-nav.open")) {
      event.preventDefault(); closeSiteNavigation(true); return;
    }
    if (connections?.contains(event.target)) {
      const links = Array.from(connections.querySelectorAll("a"));
      const summary = event.target.closest("summary");
      if (summary && ["ArrowDown", "ArrowUp"].includes(event.key)) {
        event.preventDefault(); closeLanguages(false); connections.open = true;
        links[event.key === "ArrowDown" ? 0 : links.length - 1]?.focus(); return;
      }
      if (!summary && ["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) {
        event.preventDefault();
        const index = links.indexOf(event.target.closest("a"));
        const next = event.key === "Home" ? 0 : event.key === "End" ? links.length - 1 : (index + (event.key === "ArrowDown" ? 1 : -1) + links.length) % links.length;
        links[next]?.focus(); return;
      }
    }
    if (item) {
      if (event.key === "Tab") { closeLanguages(true); return; }
      if (["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) {
        event.preventDefault();
        const items = Array.from(document.querySelectorAll("#language-menu [data-language-link]"));
        const index = items.indexOf(item);
        const next = event.key === "Home" ? 0 : event.key === "End" ? items.length - 1 : (index + (event.key === "ArrowDown" ? 1 : -1) + items.length) % items.length;
        focusLanguage(items[next]); return;
      }
      if (event.key === " ") { event.preventDefault(); item.click(); return; }
    }
    const tab = event.target.closest("[data-demo-view]");
    if (tab && ["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key)) {
      event.preventDefault();
      const raw = event.key === "End" ? true : event.key === "Home" ? false : tab.dataset.demoView !== "raw";
      selectExampleView(raw ? "raw" : "page", true);
    }
  });

  document.addEventListener("focusout", function (event) {
    const connections = connectionDropdown();
    if (connections?.contains(event.target)) {
      setTimeout(function () {
        const current = connectionDropdown();
        if (current && !current.contains(document.activeElement)) closeConnections(false);
      }, 0);
    }
    if (event.target instanceof Element && event.target.closest(".language-switch")) {
      setTimeout(function () {
        const wrapper = document.querySelector(".language-switch");
        if (wrapper && !wrapper.contains(document.activeElement)) closeLanguages(false);
      }, 0);
    }
  });
  window.addEventListener("pagehide", function () { hideToken(); dashboard?.controller.abort(); });
  window.addEventListener("pageshow", function (event) {
    if (event.persisted) { config = readConfig(); initializePage(); }
  });
  window.addEventListener("popstate", function () { loadLanguage(location.href, {history: false}); });
  // Existing server-rendered document code blocks use these trusted handlers.
  window.copyCode = function (button) {
    const block = button.closest(".code-block");
    const code = block?.querySelector("code,pre");
    if (code) return copyText(code.textContent, "Copied.");
  };
  window.copyLink = function () { return copyText(readableURL(), "Page link copied."); };
  window.copyFullText = function () {
    const value = sourceMarkdown() || document.querySelector(".markdown-body")?.innerText || "";
    return copyText(value, "Original Markdown copied.");
  };
  initializePage();
})();
