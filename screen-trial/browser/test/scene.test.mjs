// Tests of the projection and of the draw order of the room scene. Run them with all the kiosk tests:
//   scripts/test-kiosk.sh
// or alone with:
//   node --test screen-trial/browser/test/scene.test.mjs
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

import { behind, drawOrder, faceMatrix, project, screenBox, things } from "../scene.js";

const scene = JSON.parse(readFileSync(new URL("../../art/scene.json", import.meta.url), "utf8"));
const cases = JSON.parse(readFileSync(new URL("../../art/projection-cases.json", import.meta.url), "utf8"));

test("project returns the pixel of each case of projection-cases.json within 1 pixel", () => {
  assert.ok(cases.cases.length > 0);
  for (const c of cases.cases) {
    const got = project(scene.camera, c.point);
    assert.ok(Math.abs(got.x - c.pixel.x) <= 1, `x of ${JSON.stringify(c.point)}: ${got.x}, want ${c.pixel.x}`);
    assert.ok(Math.abs(got.y - c.pixel.y) <= 1, `y of ${JSON.stringify(c.point)}: ${got.y}, want ${c.pixel.y}`);
  }
});

test("faceMatrix maps each point of a plane to its projected pixel", () => {
  const origin = { x: 150.0, y: 192.8, z: 60 };
  const du = { x: 1, y: 0, z: 0 };
  const dv = { x: 0, y: 0, z: -1 };
  const [a, b, c, d, e, f] = faceMatrix(scene.camera, origin, du, dv);
  for (const [i, j] of [[0, 0], [129.8, 0], [0, 60], [40, 25]]) {
    const want = project(scene.camera, { x: origin.x + i, y: origin.y, z: origin.z - j });
    assert.ok(Math.abs(a * i + c * j + e - want.x) < 1e-9);
    assert.ok(Math.abs(b * i + d * j + f - want.y) < 1e-9);
  }
});

// overlap reports whether the pixel boxes p and q share an area.
function overlap(p, q) {
  return p.minX < q.maxX && q.minX < p.maxX && p.minY < q.maxY && q.minY < p.maxY;
}

test("the draw order holds every thing of the scene once", () => {
  const names = drawOrder(scene).map((t) => t.name);
  assert.deepEqual([...names].sort(), things(scene).map((t) => t.name).sort());
});

test("the draw order puts each thing after the things behind it", () => {
  const order = drawOrder(scene);
  const c = scene.camera;
  let pairs = 0;
  for (let i = 0; i < order.length; i++) {
    for (let j = i + 1; j < order.length; j++) {
      if (overlap(screenBox(c, order[i]), screenBox(c, order[j]))) {
        pairs++;
        assert.ok(!behind(c, order[j], order[i]), `${order[j].name} is behind ${order[i].name} but comes after it`);
      }
    }
  }
  assert.ok(pairs > 0);
});

const pairs = [
  { back: "shoe_cabinet", front: "outer_far_toilet", why: "the far wall hides the right part of the shoe cabinet" },
  { back: "outer_left", front: "closet", why: "the closet stands in front of the left wall" },
  { back: "inner_toilet_powder_room", front: "washing_machine", why: "the washing machine stands in front of the wall behind it" },
  { back: "washbasin", front: "inner_powder_room_bathroom", why: "the cut wall stands in front of the washbasin" },
  { back: "inner_powder_room_bathroom", front: "bathroom_door", why: "a door comes after its wall" },
  { back: "chair", front: "desk", why: "the chair is behind the desk" },
  { back: "dog_toilet", front: "dog", why: "the dog stands in front of the dog toilet" },
  { back: "bed", front: "balcony_window", why: "the balcony window is in front of the bed" },
  { back: "balcony_window", front: "balcony_railing", why: "the railing is in front of the window" },
];

for (const p of pairs) {
  test(`the draw order puts ${p.back} before ${p.front}: ${p.why}`, () => {
    const names = drawOrder(scene).map((t) => t.name);
    assert.ok(names.indexOf(p.back) >= 0 && names.indexOf(p.front) >= 0);
    assert.ok(names.indexOf(p.back) < names.indexOf(p.front), names.join(", "));
  });
}

test("a door on a cut wall stops at the height of the wall", () => {
  const byName = new Map(things(scene).map((t) => [t.name, t]));
  assert.equal(byName.get("bathroom_door").height, scene.inner_wall_height);
  assert.equal(byName.get("entrance_door").height, 200);
});
