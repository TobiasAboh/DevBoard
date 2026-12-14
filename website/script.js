/* ==========================================================================
   Devboard Landing Page
   - OS Detection & Multi-OS Download Hub
   - 3 Continuously Looped Demonstrations (Go, TypeScript, Python)
   - Clipboard Copy & Devboard-style Toast Notifications
   ========================================================================== */

(function () {
  "use strict";

  // --------------------------------------------------------------------------
  // 1. OS Detection & Real Download Engine
  // --------------------------------------------------------------------------
  const GITHUB_REPO = "TobiasAboh/DevBoard";
  const RELEASE_DOWNLOAD_BASE = `https://github.com/${GITHUB_REPO}/releases/latest/download`;

  const DOWNLOAD_ASSETS = {
    "windows-portable": {
      label: "DevBoard Windows Portable",
      filename: "DevBoard-windows-amd64.exe",
      localUrl: "./downloads/DevBoard-windows-amd64.exe",
      releaseUrl: `${RELEASE_DOWNLOAD_BASE}/DevBoard-windows-amd64.exe`,
    },
    "windows-installer": {
      label: "DevBoard Windows Setup",
      filename: "DevBoard-windows-amd64-installer.exe",
      localUrl: "./downloads/DevBoard-windows-amd64-installer.exe",
      releaseUrl: `${RELEASE_DOWNLOAD_BASE}/DevBoard-windows-amd64-installer.exe`,
    },
    "macos-arm64": {
      label: "DevBoard macOS (Apple Silicon)",
      filename: "DevBoard-macos-arm64.dmg",
      localUrl: "./downloads/DevBoard-macos-arm64.dmg",
      releaseUrl: `${RELEASE_DOWNLOAD_BASE}/DevBoard-macos-arm64.dmg`,
    },
    "macos-intel": {
      label: "DevBoard macOS (Intel)",
      filename: "DevBoard-macos-amd64.dmg",
      localUrl: "./downloads/DevBoard-macos-amd64.dmg",
      releaseUrl: `${RELEASE_DOWNLOAD_BASE}/DevBoard-macos-amd64.dmg`,
    },
    "linux-tarball": {
      label: "DevBoard Linux (.tar.gz)",
      filename: "DevBoard-linux-amd64.tar.gz",
      localUrl: "./downloads/DevBoard-linux-amd64.tar.gz",
      releaseUrl: `${RELEASE_DOWNLOAD_BASE}/DevBoard-linux-amd64.tar.gz`,
    },
    "linux-deb": {
      label: "DevBoard Linux (.deb)",
      filename: "DevBoard-linux-amd64.deb",
      localUrl: "./downloads/DevBoard-linux-amd64.deb",
      releaseUrl: `${RELEASE_DOWNLOAD_BASE}/DevBoard-linux-amd64.deb`,
    },
  };

  const OS_META = {
    windows: {
      label: "Download for Windows",
      primaryKey: "windows-installer",
      svg: `<svg class="icon-14" viewBox="0 0 24 24" fill="currentColor"><path d="M0 3.449L9.75 2.1v9.451H0m10.949-9.602L24 0v11.4H10.949M0 12.6h9.75v9.451L0 20.699M10.949 12.6H24V24l-12.9-1.801"/></svg>`,
    },
    macos: {
      label: "Download for macOS",
      primaryKey: "macos-arm64",
      svg: `<svg class="icon-14" viewBox="0 0 24 24" fill="currentColor"><path d="M18.71 19.5c-.83 1.24-1.71 2.45-3.05 2.47-1.34.03-1.77-.79-3.29-.79-1.53 0-2 .77-3.27.82-1.31.05-2.3-1.32-3.14-2.53C4.25 17 2.94 12.45 4.7 9.39c.87-1.52 2.43-2.48 4.12-2.51 1.28-.02 2.5.87 3.29.87.78 0 2.26-1.07 3.81-.91.65.03 2.47.26 3.64 1.98-.09.06-2.17 1.28-2.15 3.81.03 3.02 2.65 4.03 2.68 4.04-.03.07-.42 1.44-1.38 2.83M15.96 6.33c.67-.81 1.12-1.94 1-3.08-.96.04-2.13.64-2.82 1.45-.61.7-1.15 1.85-1.01 2.97 1.07.08 2.16-.53 2.83-1.34z"/></svg>`,
    },
    linux: {
      label: "Download for Linux",
      primaryKey: "linux-tarball",
      svg: `<svg class="icon-14" viewBox="0 0 24 24" fill="currentColor"><path d="M12.504 0c-.155 0-.315.008-.48.021-4.226.333-3.105 4.807-3.17 6.298-.076 1.092-.3 1.953-1.05 3.02-.885 1.051-2.127 2.75-2.716 4.521-.278.832-.41 1.684-.287 2.489a.424.424 0 00-.11.135c-.26.268-.45.6-.663.839-.199.199-.485.267-.797.4-.313.136-.658.269-.864.68-.09.189-.136.394-.132.602 0 .199.027.4.055.536.058.399.116.728.04.97-.249.68-.28 1.145-.106 1.484.174.334.535.47.94.601.81.2 1.91.135 2.774.6.926.466 1.866.67 2.616.47.526-.116.97-.464 1.208-.946.587-.003 1.23-.269 2.26-.334.699-.058 1.574.267 2.577.2.025.134.063.198.114.333l.003.003c.391.778 1.113 1.132 1.884 1.071.771-.06 1.592-.536 2.257-1.306.631-.765 1.683-1.084 2.378-1.503.348-.199.629-.469.649-.853.023-.4-.2-.811-.714-1.376v-.097l-.003-.003c-.17-.2-.25-.535-.338-.926-.085-.401-.182-.786-.492-1.046h-.003c-.059-.054-.123-.067-.188-.135a.357.357 0 00-.19-.064c.431-1.278.264-2.55-.173-3.694-.533-1.41-1.465-2.638-2.175-3.483-.796-1.005-1.576-1.957-1.56-3.368.026-2.152.236-6.133-3.544-6.139z"/></svg>`,
    },
  };

  function detectOS() {
    const platform = (
      (navigator.userAgentData && navigator.userAgentData.platform) ||
      navigator.platform ||
      navigator.userAgent ||
      ""
    ).toLowerCase();

    if (platform.includes("mac")) return "macos";
    if (platform.includes("linux") || platform.includes("x11")) return "linux";
    return "windows";
  }

  function setActiveOS(os) {
    document.querySelectorAll(".os-tab").forEach((tab) => {
      const isMatch = tab.dataset.os === os;
      tab.classList.toggle("active", isMatch);
      tab.setAttribute("aria-selected", String(isMatch));
    });

    document.querySelectorAll(".os-panel").forEach((panel) => {
      panel.classList.toggle("active", panel.dataset.osPanel === os);
    });
  }

  function formatBytes(bytes) {
    if (!bytes || isNaN(bytes)) return "";
    const mb = bytes / (1024 * 1024);
    return `${mb.toFixed(1)} MB`;
  }

  function triggerBrowserDownload(url, filename) {
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = filename;
    anchor.style.display = "none";
    document.body.appendChild(anchor);
    anchor.click();
    anchor.remove();
  }

  // Hydrate buttons with live GitHub Release assets (and local ./downloads/ when running on localhost)
  const resolvedAssets = {};
  const isLocalHost =
    window.location.hostname === "localhost" ||
    window.location.hostname === "127.0.0.1" ||
    window.location.protocol === "file:";

  async function resolveAssetSources() {
    // 1. On localhost, check local ./downloads/ binaries first
    if (isLocalHost && window.location.protocol !== "file:") {
      await Promise.all(
        Object.entries(DOWNLOAD_ASSETS).map(async ([key, asset]) => {
          try {
            const res = await fetch(asset.localUrl, { method: "HEAD" });
            if (res.ok) {
              const len = parseInt(res.headers.get("content-length") || "0", 10);
              resolvedAssets[key] = {
                url: asset.localUrl,
                filename: asset.filename,
                size: len,
                source: "local",
              };
              const sizeEl = document.querySelector(`[data-dl-size="${key}"]`);
              if (sizeEl && len > 0) sizeEl.textContent = formatBytes(len);
            }
          } catch {
            // Ignore when local file isn't present
          }
        })
      );
    } else if (window.location.protocol === "file:") {
      ["windows-portable", "windows-installer"].forEach((key) => {
        resolvedAssets[key] = {
          url: DOWNLOAD_ASSETS[key].localUrl,
          filename: DOWNLOAD_ASSETS[key].filename,
          source: "local",
        };
      });
    }

    // 2. Fetch latest GitHub Release metadata for direct URLs, live version tag, and exact file sizes
    try {
      const relRes = await fetch(`https://api.github.com/repos/${GITHUB_REPO}/releases/latest`, {
        headers: { Accept: "application/vnd.github+json" },
      });
      if (relRes.ok) {
        const release = await relRes.json();
        const tag = release.tag_name;
        if (tag) {
          document.querySelectorAll(".version-pill, .brand-version").forEach((el) => {
            el.textContent = tag;
          });
        }
        const assets = Array.isArray(release.assets) ? release.assets : [];
        Object.entries(DOWNLOAD_ASSETS).forEach(([key, meta]) => {
          if (resolvedAssets[key]) return;
          const match = assets.find((a) => a.name === meta.filename);
          if (match && match.browser_download_url) {
            resolvedAssets[key] = {
              url: match.browser_download_url,
              filename: match.name,
              size: match.size,
              source: "github",
            };
            const sizeEl = document.querySelector(`[data-dl-size="${key}"]`);
            if (sizeEl && match.size) sizeEl.textContent = formatBytes(match.size);
          }
        });
      }
    } catch {
      // Offline or API rate-limited: direct release URLs still work below
    }

    // Sync href attributes so right-click "Save link as" works too
    document.querySelectorAll(".dl-trigger[data-dl-key]").forEach((el) => {
      const key = el.dataset.dlKey;
      const resolved = resolvedAssets[key];
      const meta = DOWNLOAD_ASSETS[key];
      if (!meta) return;
      el.setAttribute("href", resolved ? resolved.url : meta.releaseUrl);
      el.setAttribute("download", meta.filename);
    });
  }

  const detectedOS = detectOS();
  const heroPrimaryBtn = document.getElementById("hero-primary-download");
  const heroOsIcon = document.getElementById("hero-os-icon");
  const heroDownloadLabel = document.getElementById("hero-download-label");
  if (heroOsIcon && heroDownloadLabel) {
    const osMeta = OS_META[detectedOS];
    heroOsIcon.innerHTML = osMeta.svg;
    heroDownloadLabel.textContent = osMeta.label;
    if (heroPrimaryBtn) {
      const primaryAsset = DOWNLOAD_ASSETS[osMeta.primaryKey];
      heroPrimaryBtn.dataset.dlKey = osMeta.primaryKey;
      heroPrimaryBtn.setAttribute("href", primaryAsset.releaseUrl);
      heroPrimaryBtn.setAttribute("download", primaryAsset.filename);
    }
  }

  const detectedPill = document.querySelector(`[data-detected-for="${detectedOS}"]`);
  if (detectedPill) detectedPill.classList.remove("hidden");
  setActiveOS(detectedOS);

  document.querySelectorAll(".os-tab").forEach((tab) => {
    tab.addEventListener("click", () => setActiveOS(tab.dataset.os));
  });

  resolveAssetSources();

  // --------------------------------------------------------------------------
  // 2. Toasts, Download Click Handling, Clipboard & Mobile Menu
  // --------------------------------------------------------------------------
  const toastContainer = document.getElementById("site-toast");

  function showToast(message, variant = "emerald") {
    if (!toastContainer) return;
    const el = document.createElement("div");
    el.className = `site-toast-item ${variant === "amber" ? "amber" : ""}`;
    const dotClass = variant === "amber" ? "amber" : "emerald";
    el.innerHTML = `<span class="status-dot ${dotClass}"></span><span>${message}</span>`;
    toastContainer.appendChild(el);

    setTimeout(() => {
      el.style.opacity = "0";
      el.style.transform = "translateY(8px)";
      el.style.transition = "all 0.25s ease";
      setTimeout(() => el.remove(), 260);
    }, 3400);
  }

  document.querySelectorAll(".dl-trigger[data-dl-key]").forEach((link) => {
    link.addEventListener("click", (e) => {
      e.preventDefault();
      const key = link.dataset.dlKey;
      const meta = DOWNLOAD_ASSETS[key];
      if (!meta) return;

      const resolved = resolvedAssets[key];
      const targetUrl = resolved ? resolved.url : meta.releaseUrl;
      triggerBrowserDownload(targetUrl, meta.filename);
      showToast(`Downloading ${meta.filename}...`);
    });
  });

  const CHECK_SVG = `<svg class="icon-12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>`;

  const copyBtn = document.getElementById("copy-source-cmd");
  const copyLabel = document.getElementById("copy-cmd-label");
  const sourceCmd = document.getElementById("source-build-command");
  if (copyBtn && copyLabel && sourceCmd) {
    copyBtn.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(sourceCmd.textContent.trim());
        copyLabel.innerHTML = `<span class="inline-icon-label"><span>Copied</span>${CHECK_SVG}</span>`;
        showToast("Build command copied");
        setTimeout(() => {
          copyLabel.textContent = "Copy";
        }, 2000);
      } catch {
        showToast("Copy the command manually", "amber");
      }
    });
  }

  const mobileBtn = document.getElementById("mobile-menu-btn");
  const mobileNav = document.getElementById("mobile-nav");
  if (mobileBtn && mobileNav) {
    mobileBtn.addEventListener("click", () => {
      const open = mobileNav.classList.toggle("open");
      mobileBtn.textContent = open ? "close" : "menu";
      mobileBtn.setAttribute("aria-expanded", String(open));
    });
    mobileNav.querySelectorAll("a").forEach((a) => {
      a.addEventListener("click", () => {
        mobileNav.classList.remove("open");
        mobileBtn.textContent = "menu";
        mobileBtn.setAttribute("aria-expanded", "false");
      });
    });
  }

  // --------------------------------------------------------------------------
  // 3. Scroll-Triggered Fade-In for Demo Sections
  // --------------------------------------------------------------------------
  const prefersReducedMotion =
    window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  (function initScrollReveal() {
    const sections = document.querySelectorAll(".demo-section");
    if (!sections.length) return;

    if (prefersReducedMotion || !("IntersectionObserver" in window)) {
      return;
    }

    const observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            entry.target.classList.add("is-inview");
            observer.unobserve(entry.target);
          }
        });
      },
      {
        threshold: 0.14,
        rootMargin: "0px 0px -60px 0px",
      }
    );

    sections.forEach((section) => {
      section.classList.add("scroll-reveal");
      observer.observe(section);
    });
  })();

  // --------------------------------------------------------------------------
  // 4. Shared Animation Helpers (Frame-Synced & Visibility-Aware)
  // --------------------------------------------------------------------------

  function sleep(ms) {
    return new Promise((resolve) => {
      let elapsed = 0;
      let last = performance.now();
      function tick(now) {
        if (!document.hidden) elapsed += Math.min(now - last, 60);
        last = now;
        if (elapsed >= ms) resolve();
        else requestAnimationFrame(tick);
      }
      requestAnimationFrame(tick);
    });
  }

  function typeText(el, fullText, durationMs) {
    return new Promise((resolve) => {
      let elapsed = 0;
      let last = performance.now();
      function frame(now) {
        if (!document.hidden) elapsed += Math.min(now - last, 50);
        last = now;
        const t = Math.min(1, elapsed / durationMs);
        const eased = t < 0.5 ? 2 * t * t : 1 - Math.pow(-2 * t + 2, 2) / 2;
        const count = Math.max(1, Math.floor(eased * fullText.length));
        el.textContent = fullText.slice(0, count);
        if (t >= 1) {
          el.textContent = fullText;
          resolve();
        } else {
          requestAnimationFrame(frame);
        }
      }
      requestAnimationFrame(frame);
    });
  }

  function setBarPhase(barId, phaseName) {
    const bar = document.getElementById(barId);
    if (!bar) return;
    bar.querySelectorAll(".phase-step").forEach((el) => {
      el.classList.toggle("active", el.dataset.phase === phaseName);
    });
  }

  function fireBridge(bridgeEl, labelEl, labelText) {
    if (!bridgeEl) return;
    if (labelEl) labelEl.textContent = labelText;
    bridgeEl.classList.remove("firing");
    void bridgeEl.offsetWidth;
    bridgeEl.classList.add("firing");
  }

  function setChipState(chipEl, textEl, mode, text) {
    if (!chipEl || !textEl) return;
    chipEl.classList.remove("is-detecting", "is-verifying", "is-synced");
    if (mode) chipEl.classList.add(`is-${mode}`);
    textEl.textContent = text;
  }

  // --------------------------------------------------------------------------
  // 4. DEMO 1: Auto-Verification on Save (Go — fashion-store)
  // --------------------------------------------------------------------------
  (function initVerifyDemo() {
    const stage = document.getElementById("demo-stage");
    const codeOutput = document.getElementById("editor-code-output");
    const editorFilepath = document.getElementById("editor-filepath");
    const saveFlashPill = document.getElementById("save-flash-pill");
    const tabJwt = document.getElementById("tab-jwt");
    const tabJwtTest = document.getElementById("tab-jwt-test");
    const unsavedJwt = document.getElementById("unsaved-jwt");
    const unsavedJwtTest = document.getElementById("unsaved-jwt-test");
    const bridge = document.getElementById("signal-bridge");
    const bridgeLabel = document.getElementById("signal-label");
    const watcherChip = document.getElementById("watcher-chip");
    const watcherText = document.getElementById("watcher-chip-text");
    const progressCount = document.getElementById("board-progress-count");
    const progressFill = document.getElementById("board-progress-fill");
    const completeBanner = document.getElementById("board-complete-banner");

    const task2 = {
      card: document.getElementById("loop-task-2"),
      badge: document.getElementById("loop-badge-2"),
      drawer: document.getElementById("loop-drawer-2"),
      runner: document.getElementById("loop-runner-2"),
      runnerText: document.getElementById("loop-runner-text-2"),
    };
    const task3 = {
      card: document.getElementById("loop-task-3"),
      badge: document.getElementById("loop-badge-3"),
      drawer: document.getElementById("loop-drawer-3"),
      runner: document.getElementById("loop-runner-3"),
      runnerText: document.getElementById("loop-runner-text-3"),
    };

    if (!stage || !codeOutput) return;

    const SNIPPET_JWT = [
      { t: "kw", v: "func" }, { t: "p", v: " (s *" }, { t: "ty", v: "TokenService" }, { t: "p", v: ") " },
      { t: "fn", v: "GenerateTokenPair" }, { t: "p", v: "(uid " }, { t: "ty", v: "string" }, { t: "p", v: ") (*" },
      { t: "ty", v: "TokenPair" }, { t: "p", v: ", " }, { t: "ty", v: "error" }, { t: "p", v: ") {\n" },
      { t: "p", v: "  access, err := s." }, { t: "fn", v: "sign" }, { t: "p", v: "(uid, " }, { t: "str", v: '"access"' }, { t: "p", v: ", s.accessTTL)\n" },
      { t: "p", v: "  " }, { t: "kw", v: "if" }, { t: "p", v: " err != " }, { t: "kw", v: "nil" }, { t: "p", v: " {\n" },
      { t: "p", v: "    " }, { t: "kw", v: "return" }, { t: "p", v: " " }, { t: "kw", v: "nil" }, { t: "p", v: ", err\n" },
      { t: "p", v: "  }\n" },
      { t: "p", v: "  refresh, err := s." }, { t: "fn", v: "sign" }, { t: "p", v: "(uid, " }, { t: "str", v: '"refresh"' }, { t: "p", v: ", s.refreshTTL)\n" },
      { t: "p", v: "  " }, { t: "kw", v: "return" }, { t: "p", v: " &" }, { t: "ty", v: "TokenPair" }, { t: "p", v: "{Access: access, Refresh: refresh}, err\n" },
      { t: "p", v: "}" },
    ];

    const SNIPPET_TEST = [
      { t: "kw", v: "func" }, { t: "p", v: " " }, { t: "fn", v: "TestGenerateTokenPair" }, { t: "p", v: "(t *" },
      { t: "ty", v: "testing.T" }, { t: "p", v: ") {\n" },
      { t: "p", v: "  svc, err := " }, { t: "fn", v: "NewTokenService" }, { t: "p", v: "([]byte(" }, { t: "str", v: '"sec-a"' },
      { t: "p", v: "), []byte(" }, { t: "str", v: '"sec-r"' }, { t: "p", v: "))\n" },
      { t: "p", v: "  " }, { t: "kw", v: "if" }, { t: "p", v: " err != " }, { t: "kw", v: "nil" }, { t: "p", v: " { t." }, { t: "fn", v: "Fatal" }, { t: "p", v: "(err) }\n\n" },
      { t: "p", v: "  pair, err := svc." }, { t: "fn", v: "GenerateTokenPair" }, { t: "p", v: "(" }, { t: "str", v: '"usr_42"' }, { t: "p", v: ")\n" },
      { t: "p", v: "  " }, { t: "kw", v: "if" }, { t: "p", v: " err != " }, { t: "kw", v: "nil" }, { t: "p", v: " || pair.Access == " }, { t: "str", v: '""' }, { t: "p", v: " {\n" },
      { t: "p", v: "    t." }, { t: "fn", v: "Fatalf" }, { t: "p", v: "(" }, { t: "str", v: '"expected valid token pair: %v"' }, { t: "p", v: ", err)\n" },
      { t: "p", v: "  }\n" },
      { t: "p", v: "}" },
    ];

    function escapeHtml(s) {
      return s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
    }

    function renderTokensUpTo(tokens, charLimit) {
      let rem = charLimit;
      let html = "";
      for (const tok of tokens) {
        if (rem <= 0) break;
        const slice = tok.v.slice(0, rem);
        rem -= slice.length;
        const safe = escapeHtml(slice);
        html += tok.t === "p" ? safe : `<span class="tok-${tok.t}">${safe}</span>`;
      }
      return html;
    }

    function totalChars(tokens) {
      return tokens.reduce((sum, tok) => sum + tok.v.length, 0);
    }

    function typeTokens(tokens, durationMs) {
      const total = totalChars(tokens);
      return new Promise((resolve) => {
        let elapsed = 0;
        let last = performance.now();
        function frame(now) {
          if (!document.hidden) elapsed += Math.min(now - last, 50);
          last = now;
          const t = Math.min(1, elapsed / durationMs);
          const eased = t < 0.5 ? 2 * t * t : 1 - Math.pow(-2 * t + 2, 2) / 2;
          codeOutput.innerHTML = renderTokensUpTo(tokens, Math.max(1, Math.floor(eased * total)));
          if (t >= 1) {
            codeOutput.innerHTML = renderTokensUpTo(tokens, total);
            resolve();
          } else {
            requestAnimationFrame(frame);
          }
        }
        requestAnimationFrame(frame);
      });
    }

    function setProgress(done) {
      if (progressCount) progressCount.textContent = `${done} / 3 Verified`;
      if (progressFill) progressFill.style.width = `${Math.round((done / 3) * 100)}%`;
    }

    function setTaskVisual(refs, state, badgeText, runnerMode, runnerText) {
      if (!refs.card) return;
      refs.card.classList.remove("is-active", "is-verifying", "is-verified", "is-celebrating");
      if (state === "active") refs.card.classList.add("is-active");
      if (state === "verifying") refs.card.classList.add("is-verifying");
      if (state === "verified") refs.card.classList.add("is-verified");
      if (state === "celebrating") refs.card.classList.add("is-verified", "is-celebrating");

      if (refs.badge) {
        refs.badge.className = "loop-badge";
        if (state === "active") refs.badge.classList.add("in-progress");
        else if (state === "verifying") refs.badge.classList.add("verifying");
        else if (state === "verified" || state === "celebrating") refs.badge.classList.add("verified");
        else refs.badge.classList.add("queued");
        refs.badge.textContent = badgeText;
      }

      if (refs.drawer) refs.drawer.classList.toggle("open", Boolean(runnerText));
      if (refs.runner && runnerText) {
        refs.runner.classList.remove("is-running", "is-passed");
        if (runnerMode) refs.runner.classList.add(`is-${runnerMode}`);
        if (runnerMode === "passed") {
          refs.runnerText.innerHTML = `<span class="inline-icon-label">${CHECK_SVG}<span>${escapeHtml(runnerText)}</span></span>`;
        } else {
          refs.runnerText.textContent = runnerText;
        }
      }
    }

    function switchFile(file) {
      const isJwt = file === "jwt";
      if (tabJwt) tabJwt.classList.toggle("active", isJwt);
      if (tabJwtTest) tabJwtTest.classList.toggle("active", !isJwt);
      if (editorFilepath) {
        editorFilepath.textContent = isJwt
          ? "apps/api/internal/auth/jwt.go"
          : "apps/api/internal/auth/jwt_test.go";
      }
    }

    function reset() {
      switchFile("jwt");
      codeOutput.innerHTML = "";
      unsavedJwt?.classList.remove("visible");
      unsavedJwtTest?.classList.remove("visible");
      saveFlashPill?.classList.remove("visible");
      bridge?.classList.remove("firing");
      if (bridgeLabel) bridgeLabel.textContent = "FS Watch";
      setChipState(watcherChip, watcherText, "", "Monitoring");
      setProgress(1);
      setTaskVisual(task2, "active", "In Progress", "", "");
      setTaskVisual(task3, "queued", "Queued", "", "");
      completeBanner?.classList.remove("visible");
      setBarPhase("verify-phase-bar", "write");
    }

    if (prefersReducedMotion) {
      switchFile("jwt");
      codeOutput.innerHTML = renderTokensUpTo(SNIPPET_JWT, totalChars(SNIPPET_JWT));
      setProgress(3);
      setChipState(watcherChip, watcherText, "synced", "All Verified");
      setTaskVisual(task2, "verified", "Verified", "passed", "Build & AI review passed");
      setTaskVisual(task3, "verified", "Verified", "passed", "PASS • 6/6 tests (0.12s)");
      completeBanner?.classList.add("visible");
      setBarPhase("verify-phase-bar", "done");
      return;
    }

    async function loop() {
      while (true) {
        reset();
        await sleep(500);

        // Act 1: jwt.go
        setBarPhase("verify-phase-bar", "write");
        unsavedJwt?.classList.add("visible");
        await typeTokens(SNIPPET_JWT, 2500);
        await sleep(300);

        setBarPhase("verify-phase-bar", "save");
        unsavedJwt?.classList.remove("visible");
        saveFlashPill?.classList.add("visible");
        fireBridge(bridge, bridgeLabel, "jwt.go saved");
        setChipState(watcherChip, watcherText, "detecting", "File changed");
        await sleep(620);
        saveFlashPill?.classList.remove("visible");

        setBarPhase("verify-phase-bar", "verify");
        setChipState(watcherChip, watcherText, "verifying", "Auto-verifying");
        setTaskVisual(task2, "verifying", "Verifying...", "running", "go build ./... && ai-review");
        await sleep(1600);

        setBarPhase("verify-phase-bar", "done");
        setChipState(watcherChip, watcherText, "synced", "Verified");
        setTaskVisual(task2, "celebrating", "Verified", "passed", "Build & AI review passed");
        setProgress(2);
        setTaskVisual(task3, "active", "In Progress", "", "");
        await sleep(1400);

        // Act 2: jwt_test.go
        setBarPhase("verify-phase-bar", "write");
        setChipState(watcherChip, watcherText, "", "Monitoring");
        bridge?.classList.remove("firing");
        if (bridgeLabel) bridgeLabel.textContent = "FS Watch";
        task2.card?.classList.remove("is-celebrating");

        switchFile("test");
        codeOutput.innerHTML = "";
        unsavedJwtTest?.classList.add("visible");
        await sleep(220);
        await typeTokens(SNIPPET_TEST, 2500);
        await sleep(300);

        setBarPhase("verify-phase-bar", "save");
        unsavedJwtTest?.classList.remove("visible");
        saveFlashPill?.classList.add("visible");
        fireBridge(bridge, bridgeLabel, "jwt_test.go saved");
        setChipState(watcherChip, watcherText, "detecting", "File changed");
        await sleep(620);
        saveFlashPill?.classList.remove("visible");

        setBarPhase("verify-phase-bar", "verify");
        setChipState(watcherChip, watcherText, "verifying", "Running tests");
        setTaskVisual(task3, "verifying", "Verifying...", "running", "go test -v ./internal/auth/...");
        await sleep(1600);

        setBarPhase("verify-phase-bar", "done");
        setChipState(watcherChip, watcherText, "synced", "All Verified");
        setTaskVisual(task3, "celebrating", "Verified", "passed", "PASS • 6/6 tests (0.12s)");
        setProgress(3);
        completeBanner?.classList.add("visible");
        await sleep(2700);

        stage.classList.add("is-resetting");
        await sleep(400);
        reset();
        await sleep(80);
        stage.classList.remove("is-resetting");
        await sleep(320);
      }
    }

    loop();
  })();

  // --------------------------------------------------------------------------
  // 5. DEMO 2: Taskman AI Planner (TypeScript — pulse-analytics)
  // --------------------------------------------------------------------------
  (function initTaskmanDemo() {
    const stage = document.getElementById("tm-stage");
    const promptEl = document.getElementById("tm-prompt-text");
    const statusChip = document.getElementById("tm-status-chip");
    const statusText = document.getElementById("tm-status-text");
    const hintText = document.getElementById("tm-hint-text");
    const genPill = document.getElementById("tm-generate-pill");
    const genLabel = document.getElementById("tm-generate-label");
    const bridge = document.getElementById("tm-bridge");
    const bridgeLabel = document.getElementById("tm-bridge-label");
    const planCount = document.getElementById("tm-plan-count");
    const importBtn = document.getElementById("tm-import-btn");
    const importBtnText = document.getElementById("tm-import-btn-text");
    const importNote = document.getElementById("tm-import-note");

    const ctxPills = [
      document.getElementById("tm-ctx-1"),
      document.getElementById("tm-ctx-2"),
      document.getElementById("tm-ctx-3"),
      document.getElementById("tm-ctx-4"),
    ];
    const cards = [
      document.getElementById("tm-card-1"),
      document.getElementById("tm-card-2"),
      document.getElementById("tm-card-3"),
    ];

    if (!stage || !promptEl) return;

    const GOAL_PROMPT =
      "Add date range filtering and CSV export to the revenue chart with Vitest coverage";

    function reset() {
      promptEl.textContent = "";
      ctxPills.forEach((p) => p?.classList.remove("scanned"));
      cards.forEach((c) => c?.classList.remove("visible", "imported"));
      setChipState(statusChip, statusText, "", "Ready");
      if (hintText) hintText.textContent = "Describe what you want to build";
      genPill?.classList.remove("active");
      if (genLabel) genLabel.textContent = "Generate Plan";
      bridge?.classList.remove("firing");
      if (bridgeLabel) bridgeLabel.textContent = "Taskman AI";
      if (planCount) planCount.textContent = "0 tasks";
      importBtn?.classList.remove("ready", "done");
      if (importBtnText) importBtnText.textContent = "+ Import 3 Tasks";
      if (importNote) importNote.textContent = "Foundational code first, tests last";
      setBarPhase("tm-phase-bar", "prompt");
    }

    if (prefersReducedMotion) {
      promptEl.textContent = GOAL_PROMPT;
      ctxPills.forEach((p) => p?.classList.add("scanned"));
      cards.forEach((c) => c?.classList.add("visible", "imported"));
      setChipState(statusChip, statusText, "synced", "Imported");
      if (planCount) planCount.textContent = "3 tasks";
      importBtn?.classList.add("done");
      if (importBtnText) importBtnText.innerHTML = `<span class="inline-icon-label">${CHECK_SVG}<span>Imported to Board</span></span>`;
      setBarPhase("tm-phase-bar", "import");
      return;
    }

    async function loop() {
      await sleep(300);
      while (true) {
        reset();
        await sleep(450);

        // 01 Describe Goal
        setBarPhase("tm-phase-bar", "prompt");
        if (hintText) hintText.textContent = "Writing goal...";
        await typeText(promptEl, GOAL_PROMPT, 2200);
        await sleep(350);

        // 02 Scan Repo Context
        setBarPhase("tm-phase-bar", "scan");
        genPill?.classList.add("active");
        if (genLabel) genLabel.textContent = "Planning...";
        setChipState(statusChip, statusText, "detecting", "Scanning repo");
        if (hintText) hintText.textContent = "Reading symbols & test config...";

        for (let i = 0; i < ctxPills.length; i++) {
          ctxPills[i]?.classList.add("scanned");
          await sleep(220);
        }

        fireBridge(bridge, bridgeLabel, "3 tasks planned");
        await sleep(520);

        // 03 Reveal Priority-Ordered Tasks
        setBarPhase("tm-phase-bar", "plan");
        genPill?.classList.remove("active");
        if (genLabel) genLabel.textContent = "Generate Plan";
        setChipState(statusChip, statusText, "verifying", "Ordering tasks");

        for (let i = 0; i < cards.length; i++) {
          cards[i]?.classList.add("visible");
          if (planCount) planCount.textContent = `${i + 1} task${i === 0 ? "" : "s"}`;
          await sleep(360);
        }

        importBtn?.classList.add("ready");
        if (hintText) hintText.textContent = "Plan ready to review";
        await sleep(950);

        // 04 Import into Board
        setBarPhase("tm-phase-bar", "import");
        setChipState(statusChip, statusText, "synced", "Imported");
        importBtn?.classList.remove("ready");
        importBtn?.classList.add("done");
        if (importBtnText) importBtnText.innerHTML = `<span class="inline-icon-label">${CHECK_SVG}<span>Added to Board</span></span>`;
        if (importNote) importNote.textContent = "Synced to pulse-analytics";
        cards.forEach((c) => c?.classList.add("imported"));
        await sleep(2600);

        stage.classList.add("is-resetting");
        await sleep(400);
        reset();
        await sleep(80);
        stage.classList.remove("is-resetting");
        await sleep(320);
      }
    }

    loop();
  })();

  // --------------------------------------------------------------------------
  // 6. DEMO 3: AI Failure Diagnosis (Python — invoice-engine)
  // --------------------------------------------------------------------------
  (function initDiagnosisDemo() {
    const stage = document.getElementById("ai-stage");
    const tracebackEl = document.getElementById("ai-traceback-code");
    const askBtn = document.getElementById("ai-ask-btn");
    const askLabel = document.getElementById("ai-ask-label");
    const bridge = document.getElementById("ai-bridge");
    const bridgeLabel = document.getElementById("ai-bridge-label");
    const resultPane = document.getElementById("ai-result-pane");
    const statusChip = document.getElementById("ai-status-chip");
    const statusText = document.getElementById("ai-status-text");
    const placeholder = document.getElementById("ai-diag-placeholder");
    const content = document.getElementById("ai-diag-content");

    if (!stage || !tracebackEl) return;

    const TRACEBACK = [
      "FAILED tests/test_tax.py::test_eu_vat_rounding",
      "AssertionError: assert Decimal('19.995') == Decimal('20.00')",
      "",
      "  app/services/tax.py:42 in calculate_vat:",
      "    return subtotal * vat_rate",
      "1 failed, 14 passed in 0.28s",
    ].join("\n");

    function reset() {
      tracebackEl.textContent = "";
      askBtn?.classList.remove("pressed");
      if (askLabel) askLabel.textContent = "Ask AI";
      bridge?.classList.remove("firing");
      if (bridgeLabel) bridgeLabel.textContent = "On-Demand AI";
      resultPane?.classList.remove("is-scanning", "is-ready");
      setChipState(statusChip, statusText, "", "Standby");
      placeholder?.classList.remove("hidden-fade");
      content?.classList.remove("visible");
      setBarPhase("ai-phase-bar", "fail");
    }

    if (prefersReducedMotion) {
      tracebackEl.textContent = TRACEBACK;
      placeholder?.classList.add("hidden-fade");
      content?.classList.add("visible");
      resultPane?.classList.add("is-ready");
      setChipState(statusChip, statusText, "synced", "Fix Ready");
      setBarPhase("ai-phase-bar", "fix");
      return;
    }

    async function loop() {
      await sleep(600);
      while (true) {
        reset();
        await sleep(400);

        // 01 Test Failure Output Streams In
        setBarPhase("ai-phase-bar", "fail");
        await typeText(tracebackEl, TRACEBACK, 1750);
        await sleep(650);

        // 02 Ask AI Trigger
        setBarPhase("ai-phase-bar", "ask");
        askBtn?.classList.add("pressed");
        if (askLabel) askLabel.textContent = "Diagnosing...";
        fireBridge(bridge, bridgeLabel, "Analyzing trace");
        await sleep(550);

        // 03 AI Scanning & Diagnosing
        setBarPhase("ai-phase-bar", "analyze");
        resultPane?.classList.add("is-scanning");
        setChipState(statusChip, statusText, "verifying", "Diagnosing...");
        if (placeholder) placeholder.innerHTML = `<span class="mono">Inspecting app/services/tax.py...</span>`;
        await sleep(1550);

        // 04 Reveal Root Cause, Suspected File & Fix Diff
        setBarPhase("ai-phase-bar", "fix");
        askBtn?.classList.remove("pressed");
        if (askLabel) askLabel.textContent = "Ask AI";
        resultPane?.classList.remove("is-scanning");
        resultPane?.classList.add("is-ready");
        setChipState(statusChip, statusText, "synced", "Diagnosis Ready");
        placeholder?.classList.add("hidden-fade");
        content?.classList.add("visible");

        await sleep(3400);

        stage.classList.add("is-resetting");
        await sleep(400);
        reset();
        if (placeholder) placeholder.innerHTML = `<span class="mono">Waiting for failure trace...</span>`;
        await sleep(80);
        stage.classList.remove("is-resetting");
        await sleep(320);
      }
    }

    loop();
  })();
})();
