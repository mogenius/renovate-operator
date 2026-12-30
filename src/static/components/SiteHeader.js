// hasBottomMargin=false lets a page put its own bar directly underneath the brand
// strip — the dashboard's sticky toolbar does exactly that.
function SiteHeader({ version, authInfo, children, hasBottomMargin = true }) {
  const authEnabled = authInfo && authInfo.enabled;
  const showAuth = authEnabled && authInfo.authenticated;
  const base = window.__BASE_PATH__ || "";

  const authBlock = showAuth ? (
    <div className="flex items-center gap-2">
      <Tooltip content={authInfo.email}>
        <span className="text-xs sm:text-sm text-gray-600 dark:text-slate-300 truncate max-w-[120px] sm:max-w-[150px]">
          {authInfo.name || authInfo.email}
        </span>
      </Tooltip>
      <a
        href={`${base}/auth/logout`}
        className="px-2 sm:px-3 py-1.5 rounded-lg border border-gray-300 dark:border-slate-600 hover:bg-gray-100 dark:hover:bg-slate-700 transition-all text-gray-700 dark:text-slate-200 text-xs sm:text-sm font-medium"
      >
        Logout
      </a>
    </div>
  ) : (
    // Reachable without a session only when a job allows anonymous read, so the
    // page renders and offers the way to gain more than read access.
    authEnabled && (
      <a
        href={window.AuthUtils.loginUrl()}
        // Refreshed on click: filtering changes the URL without rendering this link again.
        onClick={(event) => { event.currentTarget.href = window.AuthUtils.loginUrl(); }}
        className="px-2 py-1.5 sm:px-3 sm:py-2 rounded-lg border border-gray-300 dark:border-slate-600 hover:bg-gray-100 dark:hover:bg-slate-700 transition-all text-gray-700 dark:text-slate-200 text-xs sm:text-sm font-medium"
      >
        Sign in
      </a>
    )
  );

  return (
    <header className={`bg-white dark:bg-slate-800 border-b border-gray-200 dark:border-slate-700 transition-colors duration-200 ${hasBottomMargin ? "mb-4 sm:mb-6" : ""}`}>
      <div className="max-w-7xl mx-auto">
        {/* Brand strip */}
        <div className="px-3 sm:px-6 lg:px-8 py-4 sm:py-5">
          <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
            <a href={`${base}/`} className="shrink-0">
              <img
                src={`${base}/assets/logo.png`}
                alt="Renovate Operator Logo"
                className="h-10 sm:h-16 lg:h-20 w-auto object-contain dark:brightness-0 dark:invert"
              />
            </a>

            {/* Tagline group — below md: this drops to its own row (basis-full),
                from md: up it sits inline between logo and right cluster (flex-1) */}
            <div className="order-3 md:order-2 basis-full md:basis-auto md:flex-1 flex flex-wrap items-center justify-between gap-x-2 gap-y-1 min-w-0">
              <div className="flex items-center gap-2 min-w-0">
                <div className="w-1 h-5 sm:h-6 bg-gradient-to-b from-primary to-primary-hover rounded-full flex-shrink-0"></div>
                <p className="text-gray-700 dark:text-slate-300 font-medium text-sm sm:text-base tracking-wide">
                  Renovate: The{" "}
                  <span className="text-primary font-semibold whitespace-nowrap">
                    Kubernetes-Native
                  </span>{" "}
                  Way
                </p>
              </div>
              {version && (
                <span className="text-xs text-gray-400 dark:text-slate-500 font-mono">
                  v{version}
                </span>
              )}
            </div>

            {/* Right cluster — below md: sits at row 1 right via ml-auto + order-2;
                from md: it slides to the end of the inline row */}
            <div className="order-2 md:order-3 ml-auto md:ml-0 flex items-center gap-2 shrink-0">
              {authBlock}
              <ThemeToggle />
            </div>
          </div>
        </div>

        {/* Stats strip */}
        {children && (
          <div className="px-3 sm:px-6 lg:px-8 py-3 border-t border-gray-200 dark:border-slate-700">
            <div className="grid grid-cols-2 sm:flex sm:flex-wrap items-center gap-2">
              {children}
            </div>
          </div>
        )}
      </div>
    </header>
  );
}
window.SiteHeader = SiteHeader;
