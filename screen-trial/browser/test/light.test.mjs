// Tests of the light items of the room scene: the fade, the hit test of a click, and the options in the URL.
// Also tests of the fixed lights: no click, and the strength of their light. Run them with all the kiosk tests:
//   scripts/test-kiosk.sh
// or alone with:
//   node --test screen-trial/browser/test/light.test.mjs
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

import {
  brightness,
  canvasPixel,
  clickLight,
  createLights,
  falloff,
  faceCut,
  fixedLevel,
  lightAt,
  layerAlpha,
  lightCenter,
  lightState,
  lightStrength,
  lightTint,
  litFixedLights,
  parseOptions,
  pieceInRoom,
  planeFoot,
  pointStrength,
  reaches,
  roomShare,
  startToggling,
  toFloor,
  toggled,
  wallSpans,
} from "../light.js";
import { project } from "../scene.js";

const scene = JSON.parse(readFileSync(new URL("../../art/scene.json", import.meta.url), "utf8"));
const fadeMs = scene.fade_ms;
const byName = (list, name) => list.find((x) => x.name === name);
const off = { lightsOn: false, toggleEvery: null };

// levels returns the brightness of each light of states at the time now.
function levels(states, now) {
  return Object.fromEntries([...states].map(([name, s]) => [name, brightness(s, now, fadeMs)]));
}

test("scene.json names the two light items and a fade", () => {
  assert.deepEqual(scene.lights.map((l) => l.name), ["toilet_light", "powder_room_light"]);
  assert.ok(fadeMs > 0);
});

test("toFloor is the inverse of project on the plane of an item", () => {
  for (const l of scene.lights) {
    const p = toFloor(scene.camera, project(scene.camera, l), l.z);
    assert.ok(Math.abs(p.x - l.x) < 1e-9 && Math.abs(p.y - l.y) < 1e-9, JSON.stringify(p));
  }
});

for (const l of scene.lights) {
  test(`a click inside the area of ${l.name} changes only that light`, () => {
    const states = createLights(scene, off, 0);
    // The center, and a point just inside the edge of the disc.
    for (const point of [{ x: l.x, y: l.y, z: l.z }, { x: l.x + l.r * 0.95, y: l.y, z: l.z }]) {
      assert.equal(lightAt(scene, project(scene.camera, point)), l.name);
    }
    assert.equal(clickLight(scene, states, project(scene.camera, l), 0), l.name);
    for (const other of scene.lights) {
      assert.equal(states.get(other.name).on, other.name === l.name, other.name);
    }
  });
}

test("a click outside both areas changes nothing", () => {
  const states = createLights(scene, off, 0);
  const before = structuredClone([...states]);
  const outside = [
    { x: 0, y: 0 },
    { x: 800, y: 1280 },
    project(scene.camera, { x: 174.8 + 6.5, y: 153.8, z: 240 }),
    project(scene.camera, { x: 183.8, y: 232.5, z: 0 }),
    { x: -1, y: -1 },
  ];
  for (const p of outside) {
    assert.equal(lightAt(scene, p), null, JSON.stringify(p));
    assert.equal(clickLight(scene, states, p, 100), null);
  }
  assert.deepEqual([...states], before);
});

test("with a fake time, the brightness goes from 0 to 1 over fade_ms and never decreases on the way", (t) => {
  t.mock.timers.enable({ apis: ["Date"], now: 0 });
  let s = lightState(false, Date.now());
  assert.equal(brightness(s, Date.now(), fadeMs), 0);
  s = toggled(s, Date.now(), fadeMs);
  let last = 0;
  for (let i = 1; i < fadeMs; i++) {
    t.mock.timers.tick(1);
    const b = brightness(s, Date.now(), fadeMs);
    assert.ok(b >= last && b < 1, `${b} at ${i} ms after ${last}`);
    last = b;
  }
  t.mock.timers.tick(1);
  assert.equal(brightness(s, Date.now(), fadeMs), 1);
  t.mock.timers.tick(10 * fadeMs);
  assert.equal(brightness(s, Date.now(), fadeMs), 1);
});

test("a click during a fade turns the fade around from the current brightness, with no jump", (t) => {
  t.mock.timers.enable({ apis: ["Date"], now: 0 });
  const l = byName(scene.lights, "toilet_light");
  const pixel = project(scene.camera, l);
  const states = createLights(scene, off, Date.now());
  clickLight(scene, states, pixel, Date.now());
  t.mock.timers.tick(fadeMs / 4);
  const before = brightness(states.get(l.name), Date.now(), fadeMs);
  assert.equal(before, 0.25);
  clickLight(scene, states, pixel, Date.now());
  assert.equal(brightness(states.get(l.name), Date.now(), fadeMs), before);
  let last = before;
  for (let i = 0; i < fadeMs / 4; i++) {
    t.mock.timers.tick(1);
    const b = brightness(states.get(l.name), Date.now(), fadeMs);
    assert.ok(b <= last && last - b <= 1 / fadeMs + 1e-12, `${b} after ${last}`);
    last = b;
  }
  assert.equal(last, 0);
});

test("lights=on starts with both lights on, with no fade", () => {
  const options = parseOptions("?lights=on");
  assert.deepEqual(options, { lightsOn: true, toggleEvery: null });
  assert.deepEqual(levels(createLights(scene, options, 50), 50), { toilet_light: 1, powder_room_light: 1 });
  assert.deepEqual(levels(createLights(scene, parseOptions(""), 50), 50), { toilet_light: 0, powder_room_light: 0 });
});

test("toggle-every=2000 turns both lights on and off every 2000 ms", (t) => {
  t.mock.timers.enable({ apis: ["setInterval", "Date"], now: 0 });
  const options = parseOptions("?toggle-every=2000");
  assert.deepEqual(options, { lightsOn: false, toggleEvery: 2000 });
  const states = createLights(scene, options, Date.now());
  let changes = 0;
  const id = startToggling(scene, states, options.toggleEvery, () => Date.now(), () => changes++);
  t.mock.timers.tick(1999);
  assert.deepEqual(levels(states, Date.now()), { toilet_light: 0, powder_room_light: 0 });
  t.mock.timers.tick(1);
  t.mock.timers.tick(fadeMs);
  assert.deepEqual(levels(states, Date.now()), { toilet_light: 1, powder_room_light: 1 });
  t.mock.timers.tick(2000 - fadeMs);
  assert.equal(changes, 2);
  t.mock.timers.tick(fadeMs);
  assert.deepEqual(levels(states, Date.now()), { toilet_light: 0, powder_room_light: 0 });
  clearInterval(id);
});

test("toggle-every turns both lights to the same state after a click between two turns", (t) => {
  t.mock.timers.enable({ apis: ["setInterval", "Date"], now: 0 });
  const states = createLights(scene, off, Date.now());
  const id = startToggling(scene, states, 2000, () => Date.now(), () => {});
  t.mock.timers.tick(2000);
  t.mock.timers.tick(fadeMs);
  assert.deepEqual(levels(states, Date.now()), { toilet_light: 1, powder_room_light: 1 });
  // A click turns only the toilet light off.
  clickLight(scene, states, project(scene.camera, byName(scene.lights, "toilet_light")), Date.now());
  t.mock.timers.tick(2000 - fadeMs);
  t.mock.timers.tick(fadeMs);
  assert.deepEqual(levels(states, Date.now()), { toilet_light: 0, powder_room_light: 0 });
  t.mock.timers.tick(2000 - fadeMs);
  t.mock.timers.tick(fadeMs);
  assert.deepEqual(levels(states, Date.now()), { toilet_light: 1, powder_room_light: 1 });
  clearInterval(id);
});

test("toggle-every with lights=on turns both lights off first", (t) => {
  t.mock.timers.enable({ apis: ["setInterval", "Date"], now: 0 });
  const states = createLights(scene, parseOptions("?lights=on&toggle-every=2000"), Date.now());
  const id = startToggling(scene, states, 2000, () => Date.now(), () => {});
  t.mock.timers.tick(2000);
  t.mock.timers.tick(fadeMs);
  assert.deepEqual(levels(states, Date.now()), { toilet_light: 0, powder_room_light: 0 });
  clearInterval(id);
});

const invalid = [
  "?lights=ON",
  "?lights=1",
  "?lights=",
  "?lights",
  "?toggle-every=0",
  "?toggle-every=-2000",
  "?toggle-every=2000.5",
  "?toggle-every=02000",
  "?toggle-every=2e3",
  "?toggle-every=abc",
  "?toggle-every=",
  "?toggle-every=2147483648",
  "?other=on",
];

for (const search of invalid) {
  test(`${search} changes nothing`, () => {
    assert.deepEqual(parseOptions(search), off);
  });
}

test("both options work together", () => {
  assert.deepEqual(parseOptions("?toggle-every=1&lights=on"), { lightsOn: true, toggleEvery: 1 });
  assert.deepEqual(parseOptions("?toggle-every=2147483647"), { lightsOn: false, toggleEvery: 2147483647 });
});

test("canvasPixel maps a client point to the buffer of a canvas that fits its box", () => {
  // A box twice as wide as the scene ratio: the buffer is centered with bars on both sides.
  const rect = { left: 10, top: 20, width: 1600, height: 1280 };
  assert.deepEqual(canvasPixel(rect, 1600, 2560, 10 + 400, 20), { x: 0, y: 0 });
  assert.deepEqual(canvasPixel(rect, 1600, 2560, 10 + 800, 20 + 640), { x: 800, y: 1280 });
  assert.deepEqual(canvasPixel({ left: 0, top: 0, width: 1600, height: 2560 }, 1600, 2560, 5, 7), { x: 5, y: 7 });
});

test("the light of a room covers its furniture and the faces of its walls that face it", () => {
  const room = byName(scene.rooms, "powder_room");
  assert.ok(pieceInRoom(room, byName(scene.furniture, "washing_machine")));
  assert.ok(pieceInRoom(room, byName(scene.furniture, "washbasin")));
  assert.ok(!pieceInRoom(room, byName(scene.furniture, "sofa")));
  // The wall beside the hall faces the powder room up to the bathroom, about y = 354.
  const [[from, to], ...rest] = wallSpans(scene.camera, room, byName(scene.walls, "inner_powder_room_hall"));
  assert.equal(rest.length, 0);
  assert.equal(from, 0);
  assert.ok(Math.abs(192.8 + to - 354.0) < 10, String(to));
  // The far wall of the powder room faces it; the wall to the bathroom faces the bathroom.
  assert.ok(wallSpans(scene.camera, room, byName(scene.walls, "inner_toilet_powder_room")).length > 0);
  assert.deepEqual(wallSpans(scene.camera, room, byName(scene.walls, "inner_powder_room_bathroom")), []);
  assert.deepEqual(wallSpans(scene.camera, room, byName(scene.walls, "outer_left")), []);
  // The far wall of the toilet goes on 7.6 cm past the toilet, to the missing right wall.
  const far = byName(scene.walls, "outer_far_toilet");
  assert.deepEqual(wallSpans(scene.camera, byName(scene.rooms, "toilet"), far), [[0, far.x2 - far.x1]]);
});

test("the light on a surface never increases with the distance to the item", () => {
  let last = Infinity;
  for (let d = 0; d <= 1000; d += 5) {
    assert.ok(falloff(d) <= last && falloff(d) > 0 && falloff(d) <= 1, `${falloff(d)} at ${d} cm`);
    last = falloff(d);
  }
  assert.ok(falloff(240) < falloff(40));
});

test("planeFoot gives the foot and the distance of an item over a plane", () => {
  const l = { x: 183.8, y: 232.5, z: 240 };
  assert.deepEqual(planeFoot(l, { x: 0, y: 0, z: 0 }, { x: 1, y: 0, z: 0 }, { x: 0, y: 1, z: 0 }), { x: 183.8, y: 232.5, h: 240 });
  // The far wall of the powder room, from its top down.
  const p = planeFoot(l, { x: 150, y: 192.8, z: 60 }, { x: 1, y: 0, z: 0 }, { x: 0, y: 0, z: -1 });
  assert.ok(Math.abs(p.x - 33.8) < 1e-9 && Math.abs(p.y + 180) < 1e-9 && Math.abs(p.h - 39.7) < 1e-9, JSON.stringify(p));
});

test("the strength of a light is 0 at the fade level 0 and grows with the level and the brightness", () => {
  for (const d of [0, 120, 300]) {
    assert.equal(lightStrength(0, 1, d), 0);
    assert.equal(lightStrength(0, 0.5, d), 0);
    let last = 0;
    for (let level = 0.1; level <= 1; level += 0.1) {
      const k = lightStrength(level, 1, d);
      assert.ok(k > last, `${k} at the level ${level} and ${d} cm, after ${last}`);
      last = k;
    }
    assert.ok(lightStrength(1, 0.5, d) < lightStrength(1, 1, d), `${d} cm`);
    assert.ok(lightStrength(0.5, 0.3, d) < lightStrength(0.5, 0.6, d), `${d} cm`);
  }
  assert.ok(lightStrength(1, 1, 300) < lightStrength(1, 1, 40));
});

test("warm_white and white give two different tints", () => {
  const warm = lightTint("warm_white");
  const white = lightTint("white");
  assert.notDeepEqual(warm, white);
  // Warm white is more red than blue, and white is more blue than warm white.
  assert.ok(warm[0] > warm[2]);
  assert.ok(white[2] > warm[2]);
  for (const v of [...warm, ...white]) {
    assert.ok(v >= 0 && v <= 255, String(v));
  }
  assert.throws(() => lightTint("blue"));
});

test("the alpha of the light layers is 0 at the fade level 0, 1 at the level 1, and keeps the strength of the level", () => {
  assert.equal(layerAlpha(0), 0);
  assert.equal(layerAlpha(1), 1);
  let last = 0;
  for (let level = 0.1; level < 1; level += 0.1) {
    const a = layerAlpha(level);
    assert.ok(a > last && a < 1, `${a} at the level ${level}`);
    last = a;
    for (const [b, d] of [[1, 0], [0.5, 200], [0.3, 600]]) {
      const want = lightStrength(level, b, d);
      const got = a * lightStrength(1, b, d);
      assert.ok(Math.abs(got - want) < 1e-12, `${got} for ${want} at ${level}, ${b}, ${d} cm`);
    }
  }
});

test("scene.json lists fixed lights that are on and off, and one bar", () => {
  const fixed = scene.fixed_lights;
  assert.ok(fixed.some((f) => f.on));
  assert.ok(fixed.some((f) => !f.on));
  assert.equal(fixed.filter((f) => f.kind === "bar").length, 1);
});

for (const f of scene.fixed_lights) {
  test(`a click on the pixel of the fixed light ${f.name} returns no item and changes no state`, () => {
    for (const options of [off, parseOptions("?lights=on")]) {
      const states = createLights(scene, options, 0);
      const before = structuredClone([...states]);
      const pixel = project(scene.camera, lightCenter(f));
      assert.equal(lightAt(scene, pixel), null);
      assert.equal(clickLight(scene, states, pixel, 100), null);
      assert.deepEqual([...states], before);
    }
  });
}

test("lights=on and toggle-every change only the light items, not the fixed lights", (t) => {
  t.mock.timers.enable({ apis: ["setInterval", "Date"] });
  const states = createLights(scene, parseOptions("?lights=on&toggle-every=2000"), Date.now());
  const items = scene.lights.map((l) => l.name);
  assert.deepEqual([...states.keys()], items);
  const id = startToggling(scene, states, 2000, Date.now, () => {});
  t.mock.timers.tick(2000);
  assert.deepEqual([...states.keys()], items);
  clearInterval(id);
});

test("a fixed light that is off has the strength 0, and one that is on has a strength above 0", () => {
  // The page lights a room only with litFixedLights, at fixedLevel.
  assert.deepEqual(
    litFixedLights(scene).map((f) => f.name),
    scene.fixed_lights.filter((f) => f.on).map((f) => f.name),
  );
  assert.deepEqual(litFixedLights({ ...scene, fixed_lights: undefined }), []);
  for (const f of scene.fixed_lights) {
    const lit = { ...f, on: true };
    const unlit = { ...f, on: false };
    assert.equal(fixedLevel(unlit), 0, f.name);
    assert.equal(fixedLevel(lit), 1, f.name);
    assert.equal(litFixedLights({ fixed_lights: [unlit] }).length, 0, f.name);
    assert.equal(litFixedLights({ fixed_lights: [lit] }).length, 1, f.name);
    // A point under the center of the light, and one on the floor beside it.
    const points = [
      { ...lightCenter(f), z: 0 },
      { x: lightCenter(f).x + 50, y: lightCenter(f).y, z: 30 },
    ];
    for (const p of points) {
      assert.equal(pointStrength(unlit, fixedLevel(unlit), p), 0, `${f.name} off at ${JSON.stringify(p)}`);
      assert.ok(pointStrength(lit, fixedLevel(lit), p) > 0, `${f.name} on at ${JSON.stringify(p)}`);
      assert.equal(pointStrength(f, fixedLevel(f), p) > 0, f.on, `${f.name} as scene.json has it`);
    }
  }
});

test("a point above the bar gets no light of the bar, and the desk top under the bar gets light", () => {
  const bar = scene.fixed_lights.find((f) => f.kind === "bar");
  const desk = byName(scene.furniture, "desk");
  const rack = byName(scene.furniture, "rack");
  const center = lightCenter(bar);
  // The desk top is under the bar.
  assert.ok(pieceInRoom(byName(scene.rooms, bar.room), desk));
  assert.ok(reaches(bar, desk.h));
  for (const x of [bar.x, center.x, bar.x + bar.w]) {
    const top = { x: Math.min(x, desk.x + desk.w), y: center.y, z: desk.h };
    assert.ok(top.x >= desk.x && top.y >= desk.y && top.y <= desk.y + desk.d, JSON.stringify(top));
    assert.ok(pointStrength(bar, 1, top) > 0, `desk top ${JSON.stringify(top)}`);
  }
  // A top at the height of the bar, such as the rack, gets no light.
  assert.equal(rack.h, bar.z);
  assert.equal(reaches(bar, rack.h), false);
  for (const z of [bar.z, bar.z + 1, 200, scene.wall_height]) {
    assert.equal(reaches(bar, z), false, `${z} cm`);
    assert.equal(pointStrength(bar, 1, { ...center, z }), 0, `${z} cm`);
    assert.equal(pointStrength(bar, 1, { x: center.x - 100, y: center.y, z }), 0, `${z} cm, beside the bar`);
  }
  // On a wall, the light of the bar starts at its height: the cut from the
  // top of the wall is the part above the bar.
  assert.equal(faceCut(bar, scene.wall_height), scene.wall_height - bar.z);
  assert.equal(faceCut(bar, bar.z), 0);
  assert.equal(faceCut(bar, desk.h), 0);
  // A round lamp reaches every height, and lights a point above the bar.
  const lamp = byName(scene.fixed_lights, "main_room_light_2");
  assert.equal(faceCut(lamp, scene.wall_height), 0);
  assert.ok(reaches(lamp, scene.wall_height));
  assert.ok(pointStrength(lamp, 1, { ...center, z: 200 }) > 0);
});

test("the lit layers of the lights in one room add up to the light of brightness 1 at most", () => {
  const lights = [...scene.lights, ...litFixedLights(scene)];
  const rooms = new Set(lights.map((l) => l.room));
  for (const room of rooms) {
    const inRoom = lights.filter((l) => l.room === room);
    const sum = inRoom.reduce((total, l) => total + l.brightness * roomShare(lights, l), 0);
    const plain = inRoom.reduce((total, l) => total + l.brightness, 0);
    assert.ok(Math.abs(sum - Math.min(1, plain)) < 1e-12, `${room}: ${sum}`);
    for (const l of inRoom) {
      const share = roomShare(lights, l);
      assert.ok(share > 0 && share <= 1, `${l.name}: ${share}`);
    }
  }
  // The hall holds three lights that are on, and the toilet one light item.
  assert.equal(roomShare(lights, byName(scene.fixed_lights, "hall_light_1")), 1 / 2.4);
  assert.equal(roomShare(lights, byName(scene.lights, "toilet_light")), 1);
  // A light item counts with a fixed light that is on in its room.
  const washbasin = { ...byName(scene.fixed_lights, "washbasin_light"), on: true };
  const withWashbasin = [...scene.lights, ...litFixedLights({ fixed_lights: [washbasin] })];
  assert.equal(roomShare(withWashbasin, byName(scene.lights, "powder_room_light")), 1 / 1.3);
});
