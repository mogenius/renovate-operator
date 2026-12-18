// Covers pinning projects to the dashboard's Pinned section — a per-browser
// favourite list kept in localStorage, never sent to the operator.
//
// A project is identified by namespace/job/project, never by its name alone,
// because the same repository can be tracked by several RenovateJobs. The tests
// below pin that identity: pinning from a card moves the project into the
// section, the choice survives a reload, projects from different jobs are
// grouped above the cards, and two jobs tracking the same repository stay
// apart.

import { test, expect } from "../fixtures/dashboardFixture.mjs";
import {
  buildMultiJobDashboard,
  buildDashboardWithSharedProjectNames,
} from "../fixtures/renovateJobsFixture.mjs";

test.describe("pinned projects", () => {
  test("pinning a project from a card moves it into the Pinned section", async ({ dashboard }) => {
    const renovateJobs = buildMultiJobDashboard({ jobCount: 2, projectsPerJob: 3 });

    await dashboard.open(renovateJobs);

    // No pins yet, so no section at all.
    await expect(dashboard.pinnedSection).toHaveCount(0);

    await dashboard.pinButton("acme/service-1-1").click();

    await expect(dashboard.pinnedSection).toBeVisible();
    expect(await dashboard.pinnedProjectNames()).toEqual(["acme/service-1-1"]);
    // The row's own control flipped to unpin, and the project stayed in its card.
    await expect(dashboard.pinButton("acme/service-1-1")).toHaveAccessibleName("Unpin acme/service-1-1");
    // Persisted as the composite key: namespace/job/project.
    expect(await dashboard.readStoredPinnedProjectKeys()).toEqual([
      "renovate/team-01/acme/service-1-1",
    ]);
  });

  test("unpinning from the section removes the project again", async ({ dashboard }) => {
    const renovateJobs = buildMultiJobDashboard({ jobCount: 2, projectsPerJob: 3 });

    await dashboard.open(renovateJobs);
    await dashboard.pinButton("acme/service-1-1").click();
    await expect(dashboard.pinnedSection).toBeVisible();

    await dashboard.unpinButton("acme/service-1-1").click();

    await expect(dashboard.pinnedSection).toHaveCount(0);
    await expect(dashboard.pinButton("acme/service-1-1")).toHaveAccessibleName("Pin acme/service-1-1");
    expect(await dashboard.readStoredPinnedProjectKeys()).toEqual([]);
  });

  test("survives a reload, like the other per-browser UI state", async ({ dashboard }) => {
    const renovateJobs = buildMultiJobDashboard({ jobCount: 2, projectsPerJob: 3 });

    await dashboard.open(renovateJobs);
    await dashboard.pinButton("acme/service-1-1").click();
    expect(await dashboard.readStoredPinnedProjectKeys()).toEqual([
      "renovate/team-01/acme/service-1-1",
    ]);

    await dashboard.reload();

    await expect(dashboard.pinnedSection).toBeVisible();
    expect(await dashboard.pinnedProjectNames()).toEqual(["acme/service-1-1"]);
  });

  test("groups pins from every job above the job cards", async ({ dashboard }) => {
    const renovateJobs = buildMultiJobDashboard({ jobCount: 2, projectsPerJob: 3 });

    await dashboard.open(renovateJobs);
    await dashboard.pinButton("acme/service-1-1").click();
    await dashboard.pinButton("acme/service-2-2").click();

    expect(await dashboard.pinnedProjectNames()).toEqual([
      "acme/service-1-1",
      "acme/service-2-2",
    ]);
    expect(await dashboard.readStoredPinnedProjectKeys()).toEqual([
      "renovate/team-01/acme/service-1-1",
      "renovate/team-02/acme/service-2-2",
    ]);

    // Unpinning one job's pin leaves the other job's pin alone.
    await dashboard.unpinButton("acme/service-2-2").click();
    expect(await dashboard.pinnedProjectNames()).toEqual(["acme/service-1-1"]);
  });

  test("keeps two jobs with the same repository apart", async ({ dashboard }) => {
    await dashboard.open(buildDashboardWithSharedProjectNames());

    // Both jobs track acme/shared. Pinning it in team-alpha must not pin it in
    // team-beta: the pins stay separate because their keys carry the job.
    await dashboard.pinButtonInJob("team-alpha", "acme/shared").click();
    await expect(dashboard.pinnedSection).toBeVisible();
    expect(await dashboard.readStoredPinnedProjectKeys()).toEqual([
      "renovate/team-alpha/acme/shared",
    ]);
    await expect(dashboard.pinButtonInJob("team-beta", "acme/shared")).toHaveAccessibleName(
      "Pin acme/shared",
    );

    // Pinning the same repository from the other job adds a second, distinct pin.
    await dashboard.pinButtonInJob("team-beta", "acme/shared").click();
    await expect(dashboard.pinnedSection.locator('[data-testid="pinned-project-name"]')).toHaveCount(2);
    expect(await dashboard.readStoredPinnedProjectKeys()).toEqual([
      "renovate/team-alpha/acme/shared",
      "renovate/team-beta/acme/shared",
    ]);
  });

  test("pins work from the stacked card layout below the lg breakpoint", async ({ dashboard, page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    const renovateJobs = buildMultiJobDashboard({ jobCount: 1, projectsPerJob: 3 });

    await dashboard.open(renovateJobs);

    await dashboard.pinButton("acme/service-1-1").click();

    await expect(dashboard.pinnedSection).toBeVisible();
    expect(await dashboard.pinnedProjectNames()).toEqual(["acme/service-1-1"]);
    expect(await dashboard.readStoredPinnedProjectKeys()).toEqual([
      "renovate/team-01/acme/service-1-1",
    ]);
  });
});
