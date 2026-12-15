// Covers the logs page's framing and its connection states: where the logs
// came from, how to get back, and what a dropped or failed stream reports
// instead of claiming the run completed.

import { test, expect } from "@playwright/test";

import {
  buildRenovateRunLog,
  encodeLogStream,
} from "../fixtures/renovateLogsFixture.mjs";

const BASE_PATH = (process.env.BASE_PATH ?? "").trim().replace(/^\/+|\/+$/g, "");
const LOGS_PATH = BASE_PATH === "" ? "/logs" : `/${BASE_PATH}/logs`;
const DASHBOARD_HREF = BASE_PATH === "" ? "/" : `/${BASE_PATH}/`;

const TARGET = {
  namespace: "renovate",
  renovate: "team-01",
  project: "acme/service-1-1",
};
const QUERY = new URLSearchParams(TARGET).toString();

const SSE_HEADERS = {
  "Content-Type": "text/event-stream",
  "Cache-Control": "no-cache",
};

/** Frames for entries without the `done` event: the connection then closes. */
function partialStream(entries) {
  return entries.map((entry) => `data: ${JSON.stringify(entry)}\n\n`).join("");
}

function stubStream(page, handler) {
  return page.route(
    (url) => url.pathname.endsWith("/api/v1/logs"),
    handler,
  );
}

test.describe("logs page context and stream states", () => {
  test("shows namespace, job and project, and links back to the dashboard", async ({ page }) => {
    const entries = buildRenovateRunLog();
    await stubStream(page, (route) =>
      route.fulfill({ status: 200, headers: SSE_HEADERS, body: encodeLogStream(entries) }),
    );

    await page.goto(`${LOGS_PATH}?${QUERY}`);
    await expect(page.getByText("Completed", { exact: true })).toBeVisible();

    const context = page.getByTestId("logs-context");
    await expect(context).toContainText("Namespace renovate");
    await expect(context).toContainText("Job team-01");
    await expect(context).toContainText("Project acme/service-1-1");

    await expect(page.getByTestId("logs-back-link")).toHaveAttribute("href", DASHBOARD_HREF);
    await expect(context.getByRole("link", { name: "acme/service-1-1" })).toHaveAttribute(
      "href",
      `${DASHBOARD_HREF}?search=${encodeURIComponent(TARGET.project)}`,
    );
  });

  test("a dropped stream is called disconnected, keeps the entries and can be retried", async ({
    page,
  }) => {
    const entries = buildRenovateRunLog();
    const firstEntries = entries.slice(0, 3);
    let calls = 0;

    await stubStream(page, (route) => {
      calls++;
      if (calls === 1) {
        return route.fulfill({
          status: 200,
          headers: SSE_HEADERS,
          body: partialStream(firstEntries),
        });
      }
      return route.fulfill({
        status: 200,
        headers: SSE_HEADERS,
        body: encodeLogStream(entries),
      });
    });

    await page.goto(`${LOGS_PATH}?${QUERY}`);

    await expect(page.getByRole("status").filter({ hasText: "Disconnected" })).toBeVisible();
    await expect(page.getByText("Completed", { exact: true })).toHaveCount(0);
    await expect(page.getByText(firstEntries[0].msg, { exact: true })).toBeVisible();

    await page.getByRole("button", { name: "Retry loading logs" }).click();
    await expect(page.getByText("Completed", { exact: true })).toBeVisible();
    expect(calls).toBe(2);
  });

  test("a stream that fails before any entry reports failure and offers Retry", async ({
    page,
  }) => {
    const entries = buildRenovateRunLog();
    let calls = 0;

    await stubStream(page, (route) => {
      calls++;
      if (calls === 1) {
        return route.fulfill({ status: 500, body: "boom" });
      }
      return route.fulfill({
        status: 200,
        headers: SSE_HEADERS,
        body: encodeLogStream(entries),
      });
    });

    await page.goto(`${LOGS_PATH}?${QUERY}`);

    const alert = page.getByRole("alert");
    await expect(alert).toContainText("Failed to load logs");
    await expect(page.getByText("Completed", { exact: true })).toHaveCount(0);

    await alert.getByRole("button", { name: "Retry", exact: true }).click();
    await expect(page.getByText("Completed", { exact: true })).toBeVisible();
    expect(calls).toBe(2);
  });
});
