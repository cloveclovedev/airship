// The light items of the room scene of candidate A, with no canvas, so that
// the Node tests run them: the fade of a light, the hit test of a click, the
// options in the URL, and the parts of the scene that belong to a room.
//
// The state of a light lives in the page only. Every time is in milliseconds
// on one clock that the caller gives, such as performance.now().

import { depth, project } from "./scene.js";

// lightState returns the state of a light that is on or off at the time now,
// with no fade.
export function lightState(on, now) {
  return { on, from: on ? 1 : 0, at: now };
}

// brightness returns the brightness of the light s at the time now, from 0
// (off) to 1 (on). The brightness moves at the speed of 1 in fadeMs from the
// value from, at the time at, toward the state on, and stops there.
export function brightness(s, now, fadeMs) {
  const target = s.on ? 1 : 0;
  if (!(fadeMs > 0)) {
    return target;
  }
  const step = Math.max(0, now - s.at) / fadeMs;
  return s.on ? Math.min(target, s.from + step) : Math.max(target, s.from - step);
}

// toggled returns the state of the light s after a click at the time now: the
// other state, with the fade from the current brightness, so that the
// brightness has no jump.
export function toggled(s, now, fadeMs) {
  return { on: !s.on, from: brightness(s, now, fadeMs), at: now };
}

// fading reports whether the light s still moves at the time now.
export function fading(s, now, fadeMs) {
  return brightness(s, now, fadeMs) !== (s.on ? 1 : 0);
}

// maxDelay is the greatest delay of setInterval in milliseconds.
const maxDelay = 2147483647;

// parseOptions returns the options of the page from the query string search
// of its URL:
//   lights=on         both lights start on.
//   toggle-every=<ms> both lights turn on and off every <ms> milliseconds,
//                     a whole number from 1 to the greatest delay of
//                     setInterval.
// A value that is not valid gives the default: lights off, no toggle.
export function parseOptions(search) {
  const q = new URLSearchParams(search);
  const every = q.get("toggle-every");
  let toggleEvery = null;
  if (every !== null && /^[1-9][0-9]*$/.test(every) && Number(every) <= maxDelay) {
    toggleEvery = Number(every);
  }
  return { lightsOn: q.get("lights") === "on", toggleEvery };
}

// createLights returns the states of the lights of scene at the time now, by
// the name of each light, with the options of parseOptions.
export function createLights(scene, options, now) {
  return new Map(scene.lights.map((l) => [l.name, lightState(options.lightsOn, now)]));
}

// toFloor returns the point { x, y } in cm on the level plane at the height z
// that the camera c shows at the pixel { x, y }: the inverse of project.
export function toFloor(c, pixel, z) {
  const o = project(c, { x: 0, y: 0, z });
  const ex = project(c, { x: 1, y: 0, z });
  const ey = project(c, { x: 0, y: 1, z });
  const a = ex.x - o.x;
  const b = ey.x - o.x;
  const cc = ex.y - o.y;
  const d = ey.y - o.y;
  const px = pixel.x - o.x;
  const py = pixel.y - o.y;
  const det = a * d - b * cc;
  return { x: (d * px - b * py) / det, y: (a * py - cc * px) / det };
}

// lightAt returns the name of the light item of scene at the pixel { x, y },
// or null. The area of an item is its disc on the ceiling: the radius r
// around its center, at its height z. Where two areas meet, the nearer item
// wins.
export function lightAt(scene, pixel) {
  let hit = null;
  for (const l of scene.lights) {
    const p = toFloor(scene.camera, pixel, l.z);
    if (Math.hypot(p.x - l.x, p.y - l.y) <= l.r && (hit === null || depth(scene.camera, l) > depth(scene.camera, hit))) {
      hit = l;
    }
  }
  return hit === null ? null : hit.name;
}

// clickLight turns the light at the pixel { x, y } on or off at the time now,
// and returns its name. A click outside every item changes nothing and
// returns null.
export function clickLight(scene, states, pixel, now) {
  const name = lightAt(scene, pixel);
  if (name !== null) {
    states.set(name, toggled(states.get(name), now, scene.fade_ms));
  }
  return name;
}

// startToggling turns every light of states on or off together every
// everyMs milliseconds, with the clock now, and calls changed after each
// turn. Each turn sets every light to one shared state, the other state of
// the turn before, so that a click between two turns puts the lights out of
// step only until the next turn. The first turn turns every light on,
// unless every light is on already. It returns the id of setInterval.
export function startToggling(scene, states, everyMs, now, changed) {
  let on = [...states.values()].every((s) => s.on);
  return setInterval(() => {
    const t = now();
    on = !on;
    for (const [name, s] of states) {
      if (s.on !== on) {
        states.set(name, toggled(s, t, scene.fade_ms));
      }
    }
    changed();
  }, everyMs);
}

// canvasPixel returns the pixel of the canvas buffer of width × height under
// the client point (clientX, clientY). rect is the box of the element, which
// shows the whole buffer as large as it fits, in the center
// (object-fit: contain).
export function canvasPixel(rect, width, height, clientX, clientY) {
  const k = Math.min(rect.width / width, rect.height / height);
  const left = rect.left + (rect.width - width * k) / 2;
  const top = rect.top + (rect.height - height * k) / 2;
  return { x: (clientX - left) / k, y: (clientY - top) / k };
}

// insidePolygon reports whether the point { x, y } is inside the polygon
// poly, a list of [x, y] points.
export function insidePolygon(poly, p) {
  let inside = false;
  for (let i = 0, j = poly.length - 1; i < poly.length; j = i++) {
    const [xi, yi] = poly[i];
    const [xj, yj] = poly[j];
    if (yi > p.y !== yj > p.y && p.x < ((xj - xi) * (p.y - yi)) / (yj - yi) + xi) {
      inside = !inside;
    }
  }
  return inside;
}

// wallReach is the distance in cm in front of the face of a wall at which
// wallSpans looks for the room. A room polygon stops at the inner side of
// its walls, up to 4.6 cm away. A part that stops within endReach of an end
// of the wall goes on to that end, so that the corner behind a missing wall
// is lit too.
const wallReach = 6;
const endReach = 8;

// wallSpans returns the parts of the face of the line l (a wall, a door, or
// a window) that the room lights, as a list of [from, to] in cm along l from
// (x1, y1). The face is the side of l that the camera sees. A part belongs
// to the room when the point in front of it lies in the room.
export function wallSpans(c, room, l) {
  const dx = l.x2 - l.x1;
  const dy = l.y2 - l.y1;
  const len = Math.hypot(dx, dy);
  const ux = dx / len;
  const uy = dy / len;
  // The normal toward the camera: the one with the larger depth.
  let nx = -uy;
  let ny = ux;
  if (depth(c, { x: nx, y: ny }) < 0) {
    nx = -nx;
    ny = -ny;
  }
  const spans = [];
  const steps = Math.max(1, Math.ceil(len));
  for (let i = 0; i < steps; i++) {
    const t0 = (len * i) / steps;
    const t1 = (len * (i + 1)) / steps;
    const t = (t0 + t1) / 2;
    const p = { x: l.x1 + ux * t + nx * wallReach, y: l.y1 + uy * t + ny * wallReach };
    if (!insidePolygon(room.polygon, p)) {
      continue;
    }
    const last = spans[spans.length - 1];
    if (last && Math.abs(last[1] - t0) < 1e-9) {
      last[1] = t1;
    } else {
      spans.push([t0, t1]);
    }
  }
  if (spans.length > 0 && spans[0][0] <= endReach) {
    spans[0][0] = 0;
  }
  if (spans.length > 0 && len - spans[spans.length - 1][1] <= endReach) {
    spans[spans.length - 1][1] = len;
  }
  return spans;
}

// pieceInRoom reports whether the piece p (furniture or the dog) stands in
// the room: the center of its footprint is in the room polygon.
export function pieceInRoom(room, p) {
  const center = p.shape === "cylinder" ? { x: p.cx, y: p.cy } : { x: p.x + p.w / 2, y: p.y + p.d / 2 };
  return insidePolygon(room.polygon, center);
}

// lightReach is the distance in cm from an item up to which its light is
// full. Beyond it, the light falls with the power 1.5 of the distance, softer
// than the square, so that the floor under the ceiling stays lit.
const lightReach = 120;

// falloff returns the strength from 0 to 1 of the light of an item on a
// surface at the distance d in cm from the item. It never increases with d.
export function falloff(d) {
  return d <= lightReach ? 1 : (lightReach / d) ** 1.5;
}

// planeFoot returns where the light item l stands over the plane at the
// point origin with the unit axes du and dv: the foot of the perpendicular
// in the local axes (x, y), and the distance h from the item to the plane.
export function planeFoot(l, origin, du, dv) {
  const v = { x: l.x - origin.x, y: l.y - origin.y, z: l.z - origin.z };
  const dot = (a, b) => a.x * b.x + a.y * b.y + a.z * b.z;
  const n = { x: du.y * dv.z - du.z * dv.y, y: du.z * dv.x - du.x * dv.z, z: du.x * dv.y - du.y * dv.x };
  return { x: dot(v, du), y: dot(v, dv), h: Math.abs(dot(v, n)) };
}

// tints holds the color of the light of each `color` of scene.json, as
// [red, green, blue] from 0 to 255: warm white is yellow, and white is a
// little blue.
const tints = {
  warm_white: [255, 214, 158],
  white: [232, 240, 255],
};

// lightTint returns the color [red, green, blue] of the light of the color
// name color of scene.json.
export function lightTint(color) {
  const t = tints[color];
  if (t === undefined) {
    throw new Error(`unknown light color ${color}`);
  }
  return [...t];
}

// lightStrength returns the strength of the light of an item at the fade
// level from 0 (off) to 1 (on), with its brightness of scene.json, on a
// surface at the distance d in cm from the item. It is 0 at the level 0, and
// grows in proportion to the level and to the brightness.
export function lightStrength(level, brightness, d) {
  return Math.max(0, level) * brightness * falloff(d);
}

// layerAlpha returns the alpha with which a frame paints the light layers of
// an item at the fade level from 0 (off) to 1 (on). The layers hold the
// light at full fade, so the alpha is the share of lightStrength at the
// level in lightStrength at full fade, at any brightness and distance.
export function layerAlpha(level) {
  return lightStrength(level, 1, 0) / lightStrength(1, 1, 0);
}

// lightCenter returns the point { x, y, z } in cm from which the light l
// shines: the center of a round lamp, or the middle of the underside of a
// bar.
export function lightCenter(l) {
  if (l.kind === "bar") {
    return { x: l.x + l.w / 2, y: l.y + l.d / 2, z: l.z };
  }
  return { x: l.x, y: l.y, z: l.z };
}

// lightTop returns the height in cm at and above which the light l gives no
// light. A bar faces down, so its light stops at its own height. A round
// lamp lights every height.
export function lightTop(l) {
  return l.kind === "bar" ? l.z : Infinity;
}

// lightDistance returns the distance in cm from the light l to the point p
// in cm. The light of a bar comes from the nearest point of its footprint
// at its height.
export function lightDistance(l, p) {
  if (l.kind === "bar") {
    const x = Math.min(l.x + l.w, Math.max(l.x, p.x));
    const y = Math.min(l.y + l.d, Math.max(l.y, p.y));
    return Math.hypot(p.x - x, p.y - y, p.z - l.z);
  }
  return Math.hypot(p.x - l.x, p.y - l.y, p.z - l.z);
}

// fixedLevel returns the brightness level of the fixed light f of
// scene.json: 1 when f is on, and 0 when f is off. A fixed light never
// fades.
export function fixedLevel(f) {
  return f.on ? 1 : 0;
}

// litFixedLights returns the fixed lights of scene that are on, the ones
// that light their rooms.
export function litFixedLights(scene) {
  return (scene.fixed_lights ?? []).filter((f) => fixedLevel(f) > 0);
}

// reaches reports whether the light l reaches the height z in cm: every
// height below lightTop of l.
export function reaches(l, z) {
  return z < lightTop(l);
}

// faceCut returns the length in cm from the top of a vertical face, at the
// height top, down to where the light l starts on the face. The part of the
// face above that gets no light of l. It is 0 when l reaches the whole
// face.
export function faceCut(l, top) {
  return Math.max(0, top - lightTop(l));
}

// pointStrength returns the strength of the light l at the brightness
// level, from 0 (off) to 1 (on), at the point p in cm: lightStrength at the
// distance from l to p, and 0 at a height that l does not reach.
export function pointStrength(l, level, p) {
  if (!reaches(l, p.z)) {
    return 0;
  }
  return lightStrength(level, l.brightness, lightDistance(l, p));
}

// roomShare returns the factor of the alpha of the lit layer of the light
// l among lights, so that the lit layers of the lights in one room add up
// to the light of brightness 1 at most. Canvas 2D stops each color at full
// intensity, so the sum of two or three full lights paints the walls flat
// white. lights holds every light that can be on at the same time: the
// light items and the fixed lights that are on.
export function roomShare(lights, l) {
  const total = lights.filter((x) => x.room === l.room).reduce((sum, x) => sum + x.brightness, 0);
  return Math.min(1, 1 / total);
}
