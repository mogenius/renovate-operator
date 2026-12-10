// Covers the detail a log row expands to.
//
// Renovate logs an error's stack trace as one string with a frame per line. Printed
// through JSON.stringify those line breaks became literal "\n" sequences, and the
// whole trace wrapped mid-word into an unreadable block — so the detail prints a
// multi-line value as its lines instead, and leaves every other value as JSON.

import { test, expect } from "../fixtures/logsFixture.mjs";
import {
  CONFIG_VALIDATION_ERROR_MESSAGE,
  CONFIG_VALIDATION_STACK_FRAMES,
  buildConfigValidationErrorEntry,
  buildRenovateRunLog,
} from "../fixtures/renovateLogsFixture.mjs";

function multilineValuesIn(detail) {
  return detail.getByTestId("log-entry-multiline-value");
}

test.describe("log entry detail", () => {
  test("prints a stack trace one frame per line, indented below its key", async ({ logs }) => {
    await logs.open([buildConfigValidationErrorEntry()]);
    await logs.row(CONFIG_VALIDATION_ERROR_MESSAGE).click();

    const detailText = await logs.expandedDetail(CONFIG_VALIDATION_ERROR_MESSAGE).innerText();

    expect(detailText).not.toContain("\\n");
    expect(detailText).toContain('"stack":\n      Error: config-validation\n');
    for (const frame of CONFIG_VALIDATION_STACK_FRAMES) {
      expect(detailText).toContain(`\n          ${frame}`);
    }
  });

  test("keeps every stack frame on a single line, however narrow the page", async ({ logs }) => {
    await logs.page.setViewportSize({ width: 640, height: 800 });
    await logs.open([buildConfigValidationErrorEntry()]);
    await logs.row(CONFIG_VALIDATION_ERROR_MESSAGE).click();

    const stackTrace = multilineValuesIn(logs.expandedDetail(CONFIG_VALIDATION_ERROR_MESSAGE));
    await expect(stackTrace).toHaveCount(1);

    // A line that wrapped occupies more than one line box, so the client rects of
    // its text would sit at more than one vertical position.
    const linesOccupyingSeveralRows = await stackTrace.evaluate((element) => {
      const textNode = element.firstChild;
      const lineBreaks = [...textNode.textContent.matchAll(/\n/g)].map((match) => match.index);
      return lineBreaks
        .map((lineStart, index) => {
          const range = document.createRange();
          range.setStart(textNode, lineStart + 1);
          range.setEnd(textNode, lineBreaks[index + 1] ?? textNode.textContent.length);
          const rowTops = new Set([...range.getClientRects()].map((rect) => Math.round(rect.top)));
          return rowTops.size > 1 ? range.toString() : null;
        })
        .filter(Boolean);
    });
    expect(linesOccupyingSeveralRows).toEqual([]);
  });

  test("highlights a search match inside a stack trace", async ({ logs }) => {
    await logs.open([buildConfigValidationErrorEntry()]);
    await logs.searchInput.fill("resolveConfigPresets");

    const stackTrace = multilineValuesIn(logs.expandedDetail(CONFIG_VALIDATION_ERROR_MESSAGE));
    await expect(stackTrace.locator("mark")).toHaveText("resolveConfigPresets");
  });

  test("prints an entry without multi-line values exactly as JSON", async ({ logs }) => {
    const entries = buildRenovateRunLog();
    const entry = entries.find((candidate) => candidate.msg === "Dependency extraction complete");

    await logs.open(entries);
    await logs.row(entry.msg).click();

    const detail = logs.expandedDetail(entry.msg);
    await expect(multilineValuesIn(detail)).toHaveCount(0);
    expect(await detail.textContent()).toBe(JSON.stringify(entry, null, 2));
  });
});
