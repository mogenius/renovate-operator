// Playwright fixture that boots the dashboard against a stubbed operator API.
//
// The frontend is decoupled from the backend — everything it renders arrives as
// JSON from /api/v1/* — so a route stub is enough to drive the real index.html
// through any state, without a Kubernetes cluster.

import { test as base, expect } from "@playwright/test";

const OPERATOR_VERSION = "test-version";
const BASE_PATH = (process.env.BASE_PATH ?? "").trim().replace(/^\/+|\/+$/g, "");
const DASHBOARD_PATH = BASE_PATH === "" ? "/" : `/${BASE_PATH}/`;

export const test = base.extend({
  /**
   * dashboard.open(jobs, { statFilter }) stubs the API and loads the page,
   * resolving once the jobs have rendered.
   */
  dashboard: async ({ page }, use) => {
    await use(new DashboardPage(page));
  },
});

export { expect };

class DashboardPage {
  constructor(page) {
    this.page = page;
    /** Bodies the page POSTed to /api/v1/renovate (one project), oldest first. */
    this.triggerRequests = [];
    /** Bodies the page POSTed to /api/v1/renovate/all, oldest first. */
    this.triggerAllRequests = [];
    /** Bodies the page POSTed to /api/v1/renovatejob/suspend, oldest first. */
    this.suspendRequests = [];
  }

  async stubApi(renovateJobs) {
    // Matches with and without a BASE_PATH prefix.
    await this.page.route("**/api/v1/auth/status", (route) =>
      route.fulfill({ json: { enabled: false } }),
    );
    await this.page.route("**/api/v1/version", (route) =>
      route.fulfill({ json: { version: OPERATOR_VERSION } }),
    );
    await this.page.route("**/api/v1/renovatejobs", (route) =>
      route.fulfill({ json: renovateJobs }),
    );
    // Recorded rather than only acknowledged: which projects the page names in the
    // body is the whole point of the trigger-scope spec.
    await this.page.route("**/api/v1/renovate/all", (route) => {
      this.triggerAllRequests.push(JSON.parse(route.request().postData() || "{}"));
      return route.fulfill({ json: { message: "All projects triggered" } });
    });
    await this.page.route("**/api/v1/renovate", (route) => {
      this.triggerRequests.push(JSON.parse(route.request().postData() || "{}"));
      return route.fulfill({ json: { message: "Renovate job triggered for project" } });
    });
    await this.page.route("**/api/v1/renovatejob/suspend", (route) => {
      this.suspendRequests.push(JSON.parse(route.request().postData() || "{}"));
      return route.fulfill({ json: { message: "ok" } });
    });
  }

  /**
   * @param renovateJobs payload served for /api/v1/renovatejobs
   * @param statFilter   value for the ?filter= query parameter
   * @param search       value for the ?search= query parameter
   * @param expectedJobCount how many cards should render; defaults to every job,
   *        which is not the case when a filter or search hides some of them.
   */
  async open(
    renovateJobs,
    { statFilter = null, search = null, expectedJobCount = renovateJobs.length } = {},
  ) {
    await this.stubApi(renovateJobs);
    const query = new URLSearchParams();
    if (statFilter) query.set("filter", statFilter);
    if (search) query.set("search", search);
    await this.page.goto(query.size ? `${DASHBOARD_PATH}?${query}` : DASHBOARD_PATH);
    // Babel compiles the page's JSX in the browser, so wait for real content
    // rather than a load event.
    await expect(this.jobHeadings.first()).toBeVisible();
    await expect(this.jobHeadings).toHaveCount(expectedJobCount);
  }

  async reload() {
    await this.page.reload();
    await expect(this.jobHeadings.first()).toBeVisible();
  }

  /** One <h2> per job card — the only h2 elements on the page. */
  get jobHeadings() {
    return this.page.locator("h2");
  }

  jobHeading(jobName) {
    return this.page.getByRole("heading", { name: jobName, exact: true });
  }

  /**
   * The clickable title row of a job card: the chevron, the title block and the
   * per-job controls. Everything below anchors on it rather than counting levels
   * up from the heading, which broke once the provider logo wrapped the <h2> in
   * another div. It is the nearest ancestor holding the chevron.
   */
  jobCardHeader(jobName) {
    return this.jobHeading(jobName).locator("xpath=ancestor::div[button][1]");
  }

  /**
   * The chevron button in a job card's title row. It carries aria-hidden, so it
   * has to be matched by CSS rather than by an accessibility query.
   */
  expandToggle(jobName) {
    return this.jobCardHeader(jobName).locator(
      'xpath=./button[starts-with(@aria-label, "Expand job") or starts-with(@aria-label, "Collapse job")]',
    );
  }

  async isExpanded(jobName) {
    const label = await this.expandToggle(jobName).getAttribute("aria-label");
    return label === "Collapse job details";
  }

  /** Clicking the title row is what a user does to open a card. */
  async toggle(jobName) {
    await this.jobHeading(jobName).click();
  }

  /** The "All" stat badge, the only way back from an active stat filter. */
  get clearStatFilterButton() {
    return this.page.getByRole("button", { name: /^All \d/ });
  }

  get searchInput() {
    return this.page.getByLabel("Search projects by name");
  }

  /** The bar holding the stat badges, the search box and the bulk controls. */
  get toolbar() {
    return this.page.getByTestId("dashboard-toolbar");
  }

  /** The logo link in the brand strip, which the toolbar is meant to outlive. */
  get brandLogo() {
    return this.page.getByAltText("Renovate Operator Logo");
  }

  async scrollToBottom() {
    await this.page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
    // The toolbar's shadow follows a scroll listener, so wait for it to catch up
    // rather than asserting against the pre-scroll frame.
    await expect(this.toolbar).toHaveAttribute("data-stuck", "true");
  }

  /** How far the element's top edge sits below the top of the viewport. */
  async distanceFromViewportTop(locator) {
    const box = await locator.boundingBox();
    return box === null ? null : box.y;
  }

  /**
   * A raw mouse click at the centre of where an element sits, delivered to whatever
   * is topmost at that point. `locator.click()` would refuse the shot when something
   * covers the element, which is exactly the case these assertions are about.
   */
  async clickTopmostElementAt(locator) {
    const box = await locator.boundingBox();
    await this.page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
  }

  /** One of the counters in the page header, e.g. "Open PRs" or "With Issues". */
  statBadge(label) {
    return this.page.getByRole("button", { name: new RegExp(`^${label}\\b`) });
  }

  /** The number a header counter shows — its second span. */
  async statValue(label) {
    const value = await this.statBadge(label).locator("span").last().textContent();
    return Number(value);
  }

  get toggleAllButton() {
    return this.page.getByRole("button", { name: /(Expand|Collapse) all job cards/ });
  }

  /** Project rows only exist inside expanded cards. */
  get projectRows() {
    return this.page.locator("table tbody tr");
  }

  projectCell(projectName) {
    // The cell holding a project's name. Accessible-name matching on the cell
    // would break now that the cell also holds the pin control, whose "Pin …"
    // label is part of the cell's computed name, so the cell is reached through
    // the stable data-testid on the name span instead.
    return this.page
      .locator('[data-testid="project-name"]')
      .filter({ hasText: new RegExp(`^${projectName.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}$`) })
      .locator("xpath=ancestor::td");
  }

  /**
   * The project names the expanded cards currently show, in render order. Scoped to
   * the table, the layout a card renders at this viewport; below the lg breakpoint
   * it renders stacked project cards instead.
   */
  async visibleProjectNames() {
    return this.page.locator('table tbody [data-testid="project-name"]').allTextContents();
  }

  /**
   * The gear button in a job card's title row. Located from the heading because the
   * button's aria-label is identical on every card.
   */
  executionOptionsButton(jobName) {
    return this.jobCardHeader(jobName).locator('button[aria-label="Execution options"]');
  }

  /** The popover the gear opens — execution options on top, "Hide Projects" below. */
  executionOptionsMenu(jobName) {
    // The popover renders as a sibling of the gear inside its positioning
    // wrapper, so the wrapper is the smallest element holding both.
    return this.executionOptionsButton(jobName).locator("xpath=..");
  }

  /** The heading that is only on screen while the popover is open. */
  executionOptionsPopover(jobName) {
    return this.executionOptionsMenu(jobName).getByRole("heading", { name: "Hide Projects" });
  }

  async openExecutionOptions(jobName) {
    await this.executionOptionsButton(jobName).click();
    await expect(this.executionOptionsPopover(jobName)).toBeVisible();
  }

  /**
   * A checkbox in the "Hide Projects" section. The three renovateResultStatus
   * entries append a count to their label, so match on the leading label text.
   */
  hideProjectsCheckbox(jobName, label) {
    return this.executionOptionsMenu(jobName).getByRole("checkbox", {
      name: new RegExp(`^${label.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}( \\(\\d+\\))?$`),
    });
  }

  /** Checks the named "Hide Projects" boxes and closes the popover again. */
  async hideProjects(jobName, labels) {
    await this.openExecutionOptions(jobName);
    for (const label of labels) {
      await this.hideProjectsCheckbox(jobName, label).check();
    }
    await this.closeExecutionOptions(jobName);
  }

  /**
   * While the popover is open it lays a full-page overlay over everything else, so
   * a click anywhere outside it — including on the gear — lands on that overlay and
   * dismisses the menu.
   */
  async closeExecutionOptions(jobName) {
    await this.page.mouse.click(5, 5);
    await expect(this.executionOptionsPopover(jobName)).toBeHidden();
  }

  /**
   * The card a job's title row belongs to — the header's parent, which also holds
   * the project table below it.
   */
  jobCard(jobName) {
    return this.jobCardHeader(jobName).locator("xpath=..");
  }

  /** The project names one card currently lists, in render order. */
  async projectNamesInJob(jobName) {
    return this.jobCard(jobName)
      .locator('table tbody [data-testid="project-name"]')
      .allTextContents();
  }

  /** The Suspend / Resume button in a job card's title row. */
  suspendToggle(jobName) {
    return this.jobCardHeader(jobName).getByTestId("suspend-toggle");
  }

  /** Clicks it and resolves once the page has posted, like triggerAll. */
  async toggleSuspend(jobName) {
    await this.#clickAndAwaitSuspend(this.suspendToggle(jobName));
  }

  async #clickAndAwaitSuspend(button) {
    const sent = this.page.waitForRequest(
      (request) =>
        request.method() === "POST" && request.url().includes("/api/v1/renovatejob/suspend"),
    );
    await button.click();
    await sent;
  }

  /** The toolbar's Suspend/Resume toggle; its label flips with whether every job you can suspend already is. */
  get suspendResumeAllButton() {
    return this.toolbar.getByTestId("suspend-resume-all");
  }

  /** Clicks the suspend/resume toggle and resolves once the page has posted, like toggleSuspend. */
  async toggleSuspendAll() {
    await this.#clickAndAwaitSuspend(this.suspendResumeAllButton);
  }

  /** The main half of the split trigger button in a job card's title row. */
  triggerAllButton(jobName) {
    return this.jobCardHeader(jobName).getByTestId("trigger-all");
  }

  /** The bug-icon half of it, which triggers the same scope in debug mode. */
  triggerAllDebugButton(jobName) {
    return this.jobCardHeader(jobName).getByTestId("trigger-all-debug");
  }

  /**
   * Clicks the trigger button and resolves once the page has posted, so a spec
   * never reads triggerAllRequests before the request left the browser.
   */
  async triggerAll(jobName, { debug = false } = {}) {
    const sent = this.page.waitForRequest(
      (request) =>
        request.method() === "POST" && request.url().includes("/api/v1/renovate/all"),
    );
    await (debug ? this.triggerAllDebugButton(jobName) : this.triggerAllButton(jobName)).click();
    await sent;
  }

  /**
   * The debug-run button of a project row, which opens the "Debug or dry run" dialog. Scoped to
   * the table so the `lg:hidden` card layout, which stays in the DOM at this viewport, is
   * not matched too.
   */
  debugRunButton(projectName) {
    return this.page
      .locator("table tbody tr", {
        has: this.page.getByTestId("project-name").filter({ hasText: projectName }),
      })
      .getByTestId("debug-run");
  }

  get debugRunDialog() {
    return this.page.getByRole("dialog", { name: "Debug or dry run" });
  }

  /** What the job card persisted for its "Hide Projects" selection. */
  async readStoredProjectFilters(jobKey) {
    return this.page.evaluate((key) => ({
      hiddenStatuses: JSON.parse(localStorage.getItem(`hiddenStatuses:${key}`) || "[]"),
      hideNoPRs: localStorage.getItem(`hideNoPRs:${key}`) === "true",
      hideNoIssues: localStorage.getItem(`hideNoIssues:${key}`) === "true",
    }), jobKey);
  }

  /**
   * The persisted deviations from JOB_CARDS_EXPANDED_BY_DEFAULT, not the expanded
   * jobs — with the default expanded, these are the jobs the user collapsed.
   */
  async readStoredToggledJobCardKeys() {
    return this.page.evaluate(() =>
      JSON.parse(localStorage.getItem("toggledJobCards") || "[]"),
    );
  }

  /**
   * The pin/unpin button of a project. `data-project-row` is the hook both
   * layouts share — the table row on wide screens and the stacked card below the
   * `lg` breakpoint — and the Pinned section has no such attribute, so a pin in
   * the section is never matched here.
   */
  pinButton(projectName) {
    return this.page
      .locator(`[data-project-row="${projectName}"]`)
      .getByRole("button", { name: /^(Pin|Unpin) / });
  }

  /**
   * The pin/unpin button of a project inside a specific job's card. Needed when
   * two jobs track the same repository: `data-project-row` alone would match
   * both rows.
   */
  pinButtonInJob(jobName, projectName) {
    return this.jobCard(jobName)
      .locator(`[data-project-row="${projectName}"]`)
      .getByRole("button", { name: /^(Pin|Unpin) / });
  }

  /** The "Pinned" section at the top of the dashboard, or nothing when empty. */
  get pinnedSection() {
    return this.page.getByTestId("pinned-section");
  }

  /** The project names the Pinned section currently lists, in order. */
  async pinnedProjectNames() {
    return this.page.locator('[data-testid="pinned-project-name"]').allTextContents();
  }

  /** The unpin button of one row inside the Pinned section. */
  unpinButton(projectName) {
    return this.pinnedSection.getByRole("button", {
      name: `Unpin ${projectName}`,
      exact: true,
    });
  }

  /** The composite keys (namespace/job/project) the page persisted under `pinnedProjects`. */
  async readStoredPinnedProjectKeys() {
    return this.page.evaluate(() =>
      JSON.parse(localStorage.getItem("pinnedProjects") || "[]"),
    );
  }
}
