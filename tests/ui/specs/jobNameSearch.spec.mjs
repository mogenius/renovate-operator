// Covers searching the dashboard by job name as well as by project name.
//
// Project names rarely say which job they belong to, so a job matched by its own
// name has to keep every project, not only those that happen to match too.
//
// Cards list failed projects first, hence acme/ledger ahead of acme/checkout.

import { test, expect } from "../fixtures/dashboardFixture.mjs";
import {
  buildProjectInState,
  buildRenovateJob,
} from "../fixtures/renovateJobsFixture.mjs";

const buildJobsWithUnrelatedProjectNames = () => [
  buildRenovateJob({
    name: "team-payments",
    projects: [
      buildProjectInState("acme/checkout", "completed-quiet"),
      buildProjectInState("acme/ledger", "failed-with-errors"),
    ],
  }),
  buildRenovateJob({
    name: "team-web",
    projects: [
      buildProjectInState("acme/storefront", "completed-quiet"),
      buildProjectInState("acme/payments-widget", "completed-quiet"),
    ],
  }),
];

test.describe("job name search", () => {
  test("shows every project of a job matched by name, ignoring case", async ({ dashboard }) => {
    await dashboard.open(buildJobsWithUnrelatedProjectNames(), {
      search: "Team-Payments",
      expectedJobCount: 1,
    });

    expect(await dashboard.projectNamesInJob("team-payments")).toEqual([
      "acme/ledger",
      "acme/checkout",
    ]);
  });

  test("still narrows a job to its matching projects when only those match", async ({ dashboard }) => {
    await dashboard.open(buildJobsWithUnrelatedProjectNames(), {
      search: "ledger",
      expectedJobCount: 1,
    });

    expect(await dashboard.projectNamesInJob("team-payments")).toEqual(["acme/ledger"]);
  });

  test("combines job matches and project matches for the same term", async ({ dashboard }) => {
    await dashboard.open(buildJobsWithUnrelatedProjectNames(), { search: "payments" });

    expect(await dashboard.projectNamesInJob("team-payments")).toEqual([
      "acme/ledger",
      "acme/checkout",
    ]);
    expect(await dashboard.projectNamesInJob("team-web")).toEqual(["acme/payments-widget"]);
  });

  test("keeps the stat filter applied to a job matched by name", async ({ dashboard }) => {
    await dashboard.open(buildJobsWithUnrelatedProjectNames(), {
      statFilter: "failed",
      search: "team-payments",
      expectedJobCount: 1,
    });

    expect(await dashboard.projectNamesInJob("team-payments")).toEqual(["acme/ledger"]);
  });

  test("finds a job that has no projects yet", async ({ dashboard }) => {
    await dashboard.open(
      [
        ...buildJobsWithUnrelatedProjectNames(),
        buildRenovateJob({ name: "team-new", projects: [] }),
      ],
      { search: "team-new", expectedJobCount: 1 },
    );

    await expect(dashboard.jobHeading("team-new")).toBeVisible();
  });
});
