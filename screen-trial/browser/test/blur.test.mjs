// Tests of the depth of field of the room scene. Run them with all the kiosk tests:
//   scripts/test-kiosk.sh
// or alone with:
//   node --test screen-trial/browser/test/blur.test.mjs
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

import { blurLevels, blurRadius, blurSlope, blurStep, focusBand, focusDistance, maxBlur, toCamera } from "../blur.js";
import { project } from "../scene.js";

const scene = JSON.parse(readFileSync(new URL("../../art/scene.json", import.meta.url), "utf8"));
const c = scene.camera;

test("blurRadius is 0 at the focus plane and inside the band", () => {
  for (const d of [0, 1, -1, focusBand / 2, -focusBand / 2, focusBand, -focusBand]) {
    assert.equal(blurRadius(d), 0, `distance ${d}`);
  }
});

test("blurRadius grows outside the band on both sides and never passes maxBlur", () => {
  for (const sign of [1, -1]) {
    let last = 0;
    for (let d = focusBand + 5; d <= 2000; d += 5) {
      const r = blurRadius(sign * d);
      assert.ok(r <= maxBlur, `distance ${sign * d}: ${r} passes ${maxBlur}`);
      if (r < maxBlur) {
        assert.ok(r > last, `distance ${sign * d}: ${r}, want more than ${last}`);
      } else {
        assert.ok(r >= last, `distance ${sign * d}: ${r}, want at least ${last}`);
      }
      last = r;
    }
    assert.equal(last, maxBlur, "far from the plane the radius reaches maxBlur");
  }
  assert.equal(blurRadius(focusBand + 10), blurRadius(-(focusBand + 10)));
  assert.equal(blurRadius(focusBand + 10), 10 * blurSlope);
});

test("the focus point of scene.json is on the focus plane", () => {
  assert.ok(Math.abs(focusDistance(c, c.focus)) < 1e-9);
});

test("toCamera is a unit vector at a right angle to both axes of the screen", () => {
  const n = toCamera(c);
  assert.ok(Math.abs(Math.hypot(n.x, n.y, n.z) - 1) < 1e-12);
  // A step toward the camera keeps the pixel: the projection drops that axis.
  const p = { x: 100, y: 200, z: 50 };
  const q = { x: p.x + 30 * n.x, y: p.y + 30 * n.y, z: p.z + 30 * n.z };
  const a = project(c, p);
  const b = project(c, q);
  assert.ok(Math.hypot(a.x - b.x, a.y - b.y) < 1e-9);
  // A point higher up is nearer to the camera, which looks down.
  assert.ok(focusDistance(c, { ...p, z: 100 }) > focusDistance(c, p));
});

test("the light items are sharp, the bed is in front and blurred, and the entrance door is behind and blurred", () => {
  for (const l of scene.lights) {
    assert.equal(blurRadius(focusDistance(c, l)), 0, l.name);
  }
  const bed = scene.furniture.find((p) => p.name === "bed");
  const bedDistance = focusDistance(c, { x: bed.x + bed.w / 2, y: bed.y + bed.d / 2, z: bed.h / 2 });
  assert.ok(bedDistance > focusBand, `bed at ${bedDistance}`);
  assert.ok(blurRadius(bedDistance) >= 2, `bed radius ${blurRadius(bedDistance)}`);
  const door = scene.doors.find((o) => o.name === "entrance_door");
  for (const z of [door.bottom, door.top]) {
    const d = focusDistance(c, { x: (door.x1 + door.x2) / 2, y: door.y1, z });
    assert.ok(d < -focusBand, `entrance door at height ${z}: ${d}`);
    assert.ok(blurRadius(d) >= 2, `entrance door at height ${z}: radius ${blurRadius(d)}`);
  }
});

test("blurLevels covers every distance once, each with the rounded radius", () => {
  const levels = blurLevels();
  assert.equal(levels[0].from, 0);
  assert.equal(levels.at(-1).to, Infinity);
  assert.equal(levels.at(-1).radius, maxBlur);
  for (let k = 1; k < levels.length; k++) {
    assert.equal(levels[k].from, levels[k - 1].to);
    assert.equal(levels[k].radius - levels[k - 1].radius, blurStep);
  }
  for (const level of levels) {
    const mid = level.to === Infinity ? level.from + 100 : (level.from + level.to) / 2;
    for (const d of [level.from, mid, level.to === Infinity ? 5000 : level.to]) {
      assert.ok(Math.abs(blurRadius(d) - level.radius) <= blurStep / 2 + 1e-9, `distance ${d}: ${blurRadius(d)}, level ${level.radius}`);
    }
  }
});
