// Tests of the clock formatting. Run them with all the kiosk tests:
//   scripts/test-kiosk.sh
// or alone with:
//   node --test internal/kiosk/test/clock.test.mjs
// The result is the same for every TZ, for example TZ=America/New_York.
import assert from "node:assert/strict";
import test from "node:test";

import { formatClock } from "../static/clock.js";

const cases = [
  { instant: "2026-12-06T23:59:59Z", date: "2026年12月7日（月）", time: "08:59" },
  { instant: "2026-12-07T00:00:00Z", date: "2026年12月7日（月）", time: "09:00" },
  { instant: "2026-12-07T14:59:59Z", date: "2026年12月7日（月）", time: "23:59" },
  { instant: "2026-12-07T15:00:00Z", date: "2026年12月8日（火）", time: "00:00" },
];

for (const c of cases) {
  test(`formatClock shows ${c.instant} in Asia/Tokyo`, () => {
    assert.deepEqual(formatClock(new Date(c.instant)), { time: c.time, date: c.date });
  });
}
