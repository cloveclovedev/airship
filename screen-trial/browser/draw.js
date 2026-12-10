// The painting of the room scene of candidate A with Canvas 2D. Each plane
// of the scene gets the affine matrix of faceMatrix, so a texture lies on
// the plane with no distortion. drawScene paints the floors first, then each
// thing in the order of drawOrder. drawNight paints the dark layer and the
// light of the fixed lights once. drawLights paints the light of each light
// item and the lamps over that. With a blur of createBlur, each part of the scene
// gets the blur of its distance to the focus plane.

import { blurLevels, blurRadius, focusDistance, maxBlur } from "./blur.js";
import {
  faceCut,
  fixedLevel,
  layerAlpha,
  lightCenter,
  lightStrength,
  lightTint,
  litFixedLights,
  pieceInRoom,
  planeFoot,
  pointStrength,
  reaches,
  roomShare,
  wallSpans,
} from "./light.js";
import { drawOrder, faceMatrix, openingTop, project, screenBox, spriteRect } from "./scene.js";

// tileCM is the length in cm of one 64-pixel tile of a surface texture.
const tileCM = 60;

// The darkness of a side face, as the alpha of black over the texture. The
// faces along y (facing x) get less light than the faces along x.
const shadeAlongX = 0.06;
const shadeAlongY = 0.18;

// background is the color of the screen around the home.
export const background = "#2a2320";

// down is the unit vector down the screen on a vertical plane: from the top of
// the plane to the floor.
const down = { x: 0, y: 0, z: -1 };

// setFace sets the transform of ctx to the plane at origin with the axes du
// and dv.
function setFace(ctx, c, origin, du, dv) {
  ctx.setTransform(...faceMatrix(c, origin, du, dv));
}

// fillTiles fills the current path of ctx with the surface texture img,
// repeated every tileCM in the local axes of the current transform.
function fillTiles(ctx, img) {
  const pattern = ctx.createPattern(img, "repeat");
  ctx.save();
  ctx.scale(tileCM / 64, tileCM / 64);
  ctx.fillStyle = pattern;
  ctx.fill();
  ctx.restore();
}

// shade darkens the rectangle (0, 0, w, h) of the current transform by alpha.
function shade(ctx, w, h, alpha) {
  if (alpha > 0) {
    ctx.fillStyle = `rgba(0, 0, 0, ${alpha})`;
    ctx.fillRect(0, 0, w, h);
  }
}

// drawFloor paints the floor polygon poly, a list of [x, y] points, with the
// surface texture img.
function drawFloor(ctx, c, poly, img) {
  setFace(ctx, c, { x: 0, y: 0, z: 0 }, { x: 1, y: 0, z: 0 }, { x: 0, y: 1, z: 0 });
  ctx.beginPath();
  poly.forEach(([x, y], i) => (i === 0 ? ctx.moveTo(x, y) : ctx.lineTo(x, y)));
  ctx.closePath();
  fillTiles(ctx, img);
}

// lineFrame sets the transform of ctx to the vertical plane of the line l,
// from the height top down to the floor, and returns the length of l in cm
// and the shade of the plane.
function lineFrame(ctx, c, l, top) {
  const dx = l.x2 - l.x1;
  const dy = l.y2 - l.y1;
  const len = Math.hypot(dx, dy);
  setFace(ctx, c, { x: l.x1, y: l.y1, z: top }, { x: dx / len, y: dy / len, z: 0 }, down);
  return { len, alpha: Math.abs(dx) < Math.abs(dy) ? shadeAlongY : shadeAlongX };
}

// drawWall paints a wall or a railing: the surface texture from the floor to
// its height, with a dark line on its top edge.
function drawWall(ctx, c, l, img) {
  const { len, alpha } = lineFrame(ctx, c, l, l.height);
  ctx.beginPath();
  ctx.rect(0, 0, len, l.height);
  fillTiles(ctx, img);
  shade(ctx, len, l.height, alpha);
  ctx.strokeStyle = "rgba(60, 40, 30, 0.8)";
  ctx.lineWidth = 2;
  ctx.beginPath();
  ctx.moveTo(0, 0);
  ctx.lineTo(len, 0);
  ctx.stroke();
}

// drawDoor paints the door leaf img stretched from the top of the door o to
// its bottom, cut at the height of its wall.
function drawDoor(ctx, c, scene, o, img) {
  const height = o.top - o.bottom;
  const visible = openingTop(scene, o) - o.bottom;
  const { len, alpha } = lineFrame(ctx, c, o, o.top);
  ctx.save();
  ctx.beginPath();
  ctx.rect(0, height - visible, len, visible);
  ctx.clip();
  ctx.drawImage(img, 0, 0, len, height);
  shade(ctx, len, height, alpha);
  ctx.restore();
}

// frameColor is the color of the frame of a window.
const frameColor = "#f4efe6";

// drawWindow paints the window o: the glass texture from its bottom to its
// top, in a frame of the color frame, cut at the height of its wall as a
// door.
function drawWindow(ctx, c, scene, o, img, frame) {
  const height = o.top - o.bottom;
  const visible = openingTop(scene, o) - o.bottom;
  if (visible <= 0) {
    return;
  }
  const { len } = lineFrame(ctx, c, o, o.top);
  ctx.beginPath();
  ctx.rect(0, height - visible, len, visible);
  fillTiles(ctx, img);
  ctx.strokeStyle = frame;
  ctx.lineWidth = 4;
  ctx.strokeRect(0, height - visible, len, visible);
}

// drawBox paints the box p: the top, then the side along x, then the side
// along y, the three faces that the camera sees. A furniture texture
// (64×128) has the top in its upper half and the side in its lower half. A
// surface texture (64×64) repeats on every face.
// The optional bottom is the height in cm of the underside of the box, for a
// box that does not stand on the floor.
function drawBox(ctx, c, p, img, bottom = 0) {
  const surface = img.height <= img.width;
  const paint = (w, h, sy) => {
    if (surface) {
      ctx.beginPath();
      ctx.rect(0, 0, w, h);
      fillTiles(ctx, img);
    } else {
      ctx.drawImage(img, 0, sy, 64, 64, 0, 0, w, h);
    }
  };
  setFace(ctx, c, { x: p.x, y: p.y, z: p.h }, { x: 1, y: 0, z: 0 }, { x: 0, y: 1, z: 0 });
  paint(p.w, p.d, 0);
  const h = p.h - bottom;
  setFace(ctx, c, { x: p.x, y: p.y + p.d, z: p.h }, { x: 1, y: 0, z: 0 }, down);
  paint(p.w, h, 64);
  shade(ctx, p.w, h, shadeAlongX);
  setFace(ctx, c, { x: p.x + p.w, y: p.y + p.d, z: p.h }, { x: 0, y: -1, z: 0 }, down);
  paint(p.d, h, 64);
  shade(ctx, p.d, h, shadeAlongY);
}

// drawCylinder paints the cylinder p: the side, then the top. An orthogonal
// projection keeps a level circle as an ellipse with level axes.
function drawCylinder(ctx, c, p, img) {
  const s = c.scale;
  const rx = s * p.r;
  const ry = s * p.r * Math.sin((c.elevation_deg * Math.PI) / 180);
  const bottom = project(c, { x: p.cx, y: p.cy, z: 0 });
  const top = project(c, { x: p.cx, y: p.cy, z: p.h });
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.save();
  ctx.beginPath();
  ctx.ellipse(bottom.x, bottom.y, rx, ry, 0, 0, Math.PI);
  ctx.lineTo(top.x - rx, top.y);
  ctx.lineTo(top.x + rx, top.y);
  ctx.closePath();
  ctx.clip();
  ctx.drawImage(img, 0, 64, 64, 64, top.x - rx, top.y, 2 * rx, bottom.y - top.y + ry);
  ctx.fillStyle = `rgba(0, 0, 0, ${shadeAlongX})`;
  ctx.fillRect(top.x - rx, top.y, 2 * rx, bottom.y - top.y + ry);
  ctx.restore();
  ctx.save();
  ctx.beginPath();
  ctx.ellipse(top.x, top.y, rx, ry, 0, 0, 2 * Math.PI);
  ctx.clip();
  ctx.drawImage(img, 0, 0, 64, 64, top.x - rx, top.y - ry, 2 * rx, 2 * ry);
  ctx.restore();
}

// drawSprite paints the sprite img of p upright, in the square of
// spriteRect.
function drawSprite(ctx, c, p, img) {
  const r = spriteRect(c, p);
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.drawImage(img, r.x, r.y, r.size, r.size);
}

// createBlur returns the blur that drawScene and buildLightLayers take: two
// canvases of the size of the screen. Each part is painted sharp on the
// first, and its blurred strips are added on the second.
// makeCanvas(width, height) returns a new canvas.
export function createBlur(scene, makeCanvas) {
  const scratch = makeCanvas(scene.screen.width, scene.screen.height);
  const sum = makeCanvas(scene.screen.width, scene.screen.height);
  return { scratch, ctx: scratch.getContext("2d"), sum, sumCtx: sum.getContext("2d") };
}

// blurMargin is the width in pixels around a part that its blur reaches:
// three standard deviations of the largest radius.
const blurMargin = Math.ceil(3 * maxBlur) + 2;

// stripReach is the length in cm by which the nearest and the farthest
// strip of a plane run past the part, so that they hold its blur halo past
// its corners.
const stripReach = 1000;

// floorPart returns the part of the floor polygons polys, each a list of
// [x, y] points, for paintPart.
function floorPart(c, polys) {
  const corners = polys.flat().map(([x, y]) => ({ x, y, z: 0 }));
  return {
    box: pointsBox(c, corners),
    corners,
    plane: { origin: { x: 0, y: 0, z: 0 }, du: { x: 1, y: 0, z: 0 }, dv: { x: 0, y: 1, z: 0 } },
  };
}

// thingPart returns the part of the thing t of drawOrder for paintPart. A
// wall, a railing, a door, or a window is a plane, blurred in strips. A
// piece of furniture or the dog gets one radius, of the center of its box.
function thingPart(c, t) {
  const b = t.box;
  const corners = [];
  for (const x of [b.minX, b.maxX]) {
    for (const y of [b.minY, b.maxY]) {
      for (const z of [0, t.height]) {
        corners.push({ x, y, z });
      }
    }
  }
  const part = { box: screenBox(c, t), corners };
  if (t.kind === "furniture" || t.kind === "dog") {
    part.point = { x: (b.minX + b.maxX) / 2, y: (b.minY + b.maxY) / 2, z: t.height / 2 };
  } else {
    const l = t.item;
    const len = Math.hypot(l.x2 - l.x1, l.y2 - l.y1);
    part.plane = { origin: { x: l.x1, y: l.y1, z: 0 }, du: { x: (l.x2 - l.x1) / len, y: (l.y2 - l.y1) / len, z: 0 }, dv: { x: 0, y: 0, z: 1 } };
  }
  return part;
}

// pointsBox returns the box in pixels of the points in cm.
function pointsBox(c, points) {
  const px = points.map((p) => project(c, p));
  return {
    minX: Math.min(...px.map((p) => p.x)),
    maxX: Math.max(...px.map((p) => p.x)),
    minY: Math.min(...px.map((p) => p.y)),
    maxY: Math.max(...px.map((p) => p.y)),
  };
}

// strips returns the strips of the part, one for each radius, each with its
// polygons in the local axes of the plane of the part and its box in
// pixels: the parts of the plane where blurRadius rounds to that radius, in
// front of the focus plane and behind it. Two strips touch along a line of
// equal distance. A part with no plane gets one strip with no polygon, over
// the whole part.
function strips(c, part) {
  if (part.point) {
    return [{ radius: blurRadius(focusDistance(c, part.point)), polygons: null, box: part.box }];
  }
  const { origin, du, dv } = part.plane;
  // The distance on the plane is d0 + i gi + j gj at the point (i, j).
  const d0 = focusDistance(c, origin);
  const gi = focusDistance(c, { x: c.focus.x + du.x, y: c.focus.y + du.y, z: c.focus.z + du.z });
  const gj = focusDistance(c, { x: c.focus.x + dv.x, y: c.focus.y + dv.y, z: c.focus.z + dv.z });
  const g2 = gi * gi + gj * gj;
  if (g2 < 1e-12) {
    return [{ radius: blurRadius(d0), polygons: null, box: part.box }];
  }
  const ds = part.corners.map((p) => focusDistance(c, p));
  const low = Math.min(...ds);
  const high = Math.max(...ds);
  const segments = [];
  for (const level of blurLevels()) {
    // The level covers the distances from..to in front of the plane, and
    // -to..-from behind it.
    for (const [lo, hi] of [[level.from, level.to], [-level.to, -level.from]]) {
      const a = Math.max(lo, low);
      const b = Math.min(hi, high);
      if (a < b) {
        segments.push({ radius: level.radius, lo: a, hi: b });
      }
    }
  }
  segments.sort((p, q) => p.lo - q.lo);
  // The rectangle of the part in the local axes of the plane.
  const local = part.corners.map((p) => {
    const v = { x: p.x - origin.x, y: p.y - origin.y, z: p.z - origin.z };
    return [v.x * du.x + v.y * du.y + v.z * du.z, v.x * dv.x + v.y * dv.y + v.z * dv.z];
  });
  const is = local.map(([x]) => x);
  const js = local.map(([, y]) => y);
  const rect = [
    [Math.min(...is), Math.min(...js)],
    [Math.max(...is), Math.min(...js)],
    [Math.max(...is), Math.max(...js)],
    [Math.min(...is), Math.max(...js)],
  ];
  const distance = ([x, y]) => d0 + x * gi + y * gj;
  const m = faceMatrix(c, origin, du, dv);
  const g = Math.sqrt(g2);
  const t = { x: -gj / g, y: gi / g };
  const at = (d) => ({ x: ((d - d0) / g2) * gi, y: ((d - d0) / g2) * gj });
  const pieces = segments.map((seg, k) => {
    // The box in pixels of the part of the rectangle in the strip.
    const inside = cutPolygon(cutPolygon(rect, (q) => distance(q) - seg.lo), (q) => seg.hi - distance(q));
    const box = {
      minX: Math.min(...inside.map(([x, y]) => m[0] * x + m[2] * y + m[4])),
      maxX: Math.max(...inside.map(([x, y]) => m[0] * x + m[2] * y + m[4])),
      minY: Math.min(...inside.map(([x, y]) => m[1] * x + m[3] * y + m[5])),
      maxY: Math.max(...inside.map(([x, y]) => m[1] * x + m[3] * y + m[5])),
    };
    const lo = k === 0 ? seg.lo - stripReach : seg.lo;
    const hi = k === segments.length - 1 ? seg.hi + stripReach : seg.hi;
    const p = at(lo);
    const q = at(hi);
    // far is a length in cm along the strip beyond every part of the scene.
    const far = 10000;
    const polygon = [
      [p.x + far * t.x, p.y + far * t.y],
      [q.x + far * t.x, q.y + far * t.y],
      [q.x - far * t.x, q.y - far * t.y],
      [p.x - far * t.x, p.y - far * t.y],
    ];
    return { radius: seg.radius, polygon, box };
  });
  // One strip for each radius: one clip and one copy hold both sides.
  const byRadius = new Map();
  for (const piece of pieces) {
    const strip = byRadius.get(piece.radius);
    if (strip) {
      strip.polygons.push(piece.polygon);
      strip.box = {
        minX: Math.min(strip.box.minX, piece.box.minX),
        maxX: Math.max(strip.box.maxX, piece.box.maxX),
        minY: Math.min(strip.box.minY, piece.box.minY),
        maxY: Math.max(strip.box.maxY, piece.box.maxY),
      };
    } else {
      byRadius.set(piece.radius, { radius: piece.radius, polygons: [piece.polygon], box: piece.box });
    }
  }
  return [...byRadius.values()];
}

// cutPolygon returns the part of the polygon poly, a list of [x, y] points,
// where side(point) is 0 or more.
function cutPolygon(poly, side) {
  const out = [];
  poly.forEach((p, k) => {
    const q = poly[(k + 1) % poly.length];
    const sp = side(p);
    const sq = side(q);
    if (sp >= 0) {
      out.push(p);
    }
    if ((sp >= 0) !== (sq >= 0)) {
      const f = sp / (sp - sq);
      out.push([p[0] + f * (q[0] - p[0]), p[1] + f * (q[1] - p[1])]);
    }
  });
  return out.length > 0 ? out : poly.slice(0, 1);
}

// region returns the rectangle { x, y, w, h } of whole pixels around the box
// in pixels, with the margin of the blur, within the canvas of the blur.
function region(blur, box) {
  const { width, height } = blur.scratch;
  const x = Math.max(0, Math.floor(box.minX) - blurMargin);
  const y = Math.max(0, Math.floor(box.minY) - blurMargin);
  const w = Math.min(width, Math.ceil(box.maxX) + blurMargin) - x;
  const h = Math.min(height, Math.ceil(box.maxY) + blurMargin) - y;
  return { x, y, w, h };
}

// paintPart paints with draw(ctx) one part of the scene: the floors or one
// thing. With no blur, draw paints on ctx. With a blur of createBlur, draw
// paints sharp on the first canvas of the blur. Each strip of the part is
// copied with the canvas filter blur() of its radius, within the clip of
// the strip, and added with "lighter" on the second canvas. The clips of
// two strips touch, so their partly covered edge pixels add up to the whole
// pixel, with no seam. Then the sum goes on ctx.
function paintPart(ctx, c, blur, part, draw) {
  if (!blur) {
    draw(ctx);
    return;
  }
  const all = region(blur, part.box);
  if (all.w <= 0 || all.h <= 0) {
    return;
  }
  const s = blur.ctx;
  s.setTransform(1, 0, 0, 1, 0, 0);
  s.clearRect(all.x, all.y, all.w, all.h);
  s.imageSmoothingEnabled = ctx.imageSmoothingEnabled;
  draw(s);
  s.setTransform(1, 0, 0, 1, 0, 0);
  const list = strips(c, part);
  if (list.length === 1 && list[0].polygons === null) {
    ctx.save();
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    if (list[0].radius > 0) {
      ctx.filter = `blur(${list[0].radius}px)`;
    }
    ctx.drawImage(blur.scratch, all.x, all.y, all.w, all.h, all.x, all.y, all.w, all.h);
    ctx.restore();
    return;
  }
  const sum = blur.sumCtx;
  sum.setTransform(1, 0, 0, 1, 0, 0);
  sum.clearRect(all.x, all.y, all.w, all.h);
  const { origin, du, dv } = part.plane;
  for (const { radius, polygons, box } of list) {
    const r = region(blur, box);
    if (r.w <= 0 || r.h <= 0) {
      continue;
    }
    sum.save();
    setFace(sum, c, origin, du, dv);
    sum.beginPath();
    for (const polygon of polygons) {
      polygon.forEach(([i, j], k) => (k === 0 ? sum.moveTo(i, j) : sum.lineTo(i, j)));
      sum.closePath();
    }
    sum.clip();
    sum.setTransform(1, 0, 0, 1, 0, 0);
    sum.globalCompositeOperation = "lighter";
    if (radius > 0) {
      sum.filter = `blur(${radius}px)`;
    }
    sum.drawImage(blur.scratch, r.x, r.y, r.w, r.h, r.x, r.y, r.w, r.h);
    sum.restore();
  }
  ctx.save();
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.drawImage(blur.sum, all.x, all.y, all.w, all.h, all.x, all.y, all.w, all.h);
  ctx.restore();
}

// paintSpans fills with color the parts spans, a list of [from, to] in cm,
// of the face of the line l, from the height top down to the height bottom.
function paintSpans(ctx, c, l, top, bottom, spans, color) {
  if (top <= bottom || spans.length === 0) {
    return;
  }
  lineFrame(ctx, c, l, top);
  ctx.fillStyle = color;
  for (const [from, to] of spans) {
    ctx.fillRect(from, 0, to - from, top - bottom);
  }
}

// drawScene paints the whole scene on ctx, a 2D context of a canvas of the
// size of scene.screen. images maps each texture name to a decoded image.
// The optional paint changes what the scene looks like, for a mask:
// imageOf(item) returns the image of each floor and thing, spansOf(item)
// returns the parts of each wall, door, and window to fill with spanColor
// after the image, and frameColor is the color of the frames of the
// windows. The optional blur of createBlur blurs each part by its distance
// to the focus plane.
export function drawScene(ctx, scene, images, paint = {}) {
  const c = scene.camera;
  const imageOf = paint.imageOf ?? ((item) => images.get(item.texture));
  const spansOf = paint.spansOf ?? (() => []);
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.imageSmoothingEnabled = false;
  ctx.fillStyle = background;
  ctx.fillRect(0, 0, scene.screen.width, scene.screen.height);
  const floors = [...scene.base_floors, ...scene.rooms];
  paintPart(ctx, c, paint.blur, floorPart(c, floors.map((f) => f.polygon)), (ctx) => {
    for (const f of floors) {
      drawFloor(ctx, c, f.polygon, imageOf(f));
    }
  });
  for (const t of drawOrder(scene)) {
    paintPart(ctx, c, paint.blur, thingPart(c, t), (ctx) => drawThing(ctx, scene, t, imageOf(t.item), paint, spansOf));
  }
  ctx.setTransform(1, 0, 0, 1, 0, 0);
}

// drawThing paints the thing t of drawOrder with the image img, as
// drawScene describes.
function drawThing(ctx, scene, t, img, paint, spansOf) {
  const c = scene.camera;
  switch (t.kind) {
    case "wall":
    case "railing":
      drawWall(ctx, c, t.item, img);
      paintSpans(ctx, c, t.item, t.item.height, 0, spansOf(t.item), paint.spanColor);
      break;
    case "door":
      drawDoor(ctx, c, scene, t.item, img);
      paintSpans(ctx, c, t.item, openingTop(scene, t.item), t.item.bottom, spansOf(t.item), paint.spanColor);
      break;
    case "window":
      drawWindow(ctx, c, scene, t.item, img, paint.frameColor ?? frameColor);
      paintSpans(ctx, c, t.item, openingTop(scene, t.item), t.item.bottom, spansOf(t.item), paint.spanColor);
      break;
    case "furniture":
      if (t.item.shape === "cylinder") {
        drawCylinder(ctx, c, t.item, img);
      } else {
        drawBox(ctx, c, t.item, img);
      }
      break;
    case "dog":
      drawSprite(ctx, c, t.item, img);
      break;
  }
}

// textureNames returns each texture name that scene uses, once.
export function textureNames(scene) {
  const names = new Set();
  for (const list of [scene.base_floors, scene.rooms, scene.walls, scene.doors, scene.windows, scene.furniture, scene.railings, [scene.dog], scene.lights, scene.fixed_lights ?? []]) {
    for (const item of list) {
      names.add(item.texture);
    }
  }
  return [...names];
}

// The look of the light. One dark layer covers the whole scene: night at
// the alpha darkOff. The lights are the only source of brightness. A light
// item or a fixed light that is on lightens the dark layer on its room
// toward the alpha darkOn, and adds its room again, tinted by the color of
// the light: each face of the room gets the strength of lightStrength at
// its distance to the light. The light stays in its own room, because
// Canvas 2D cannot stop light at a wall. A bar faces down: the faces at and
// above its height get none of its light.
const darkOff = 0.72;
const darkOn = 0.25;
const night = "#0b0a18";
// lightGain is the strength of the tinted light at full strength.
const lightGain = 0.7;
// gradientReach is the radius in cm of the gradient of the light on one
// plane, and gradientStops the number of its color stops.
const gradientReach = 600;
const gradientStops = 16;
// glowRadius is the radius of the glow around an item, in item radii.
const glowRadius = 6;

// glowColor returns the color of the glow of the light l at the strength k
// from 0 to 1: the tint of its color.
function glowColor(l, k, alpha = 1) {
  const [r, g, b] = lightTint(l.color).map((v) => Math.round(v * k));
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

// lightColor returns the color of the light of the item l at full fade on a
// surface at the distance d in cm: the tint of its color at the strength of
// its brightness and d.
function lightColor(l, d) {
  return strengthColor(l, lightStrength(1, l.brightness, d));
}

// strengthColor returns the color of the light of the item l at the
// strength k: the tint of its color, times lightGain and k.
function strengthColor(l, k) {
  const [r, g, b] = lightTint(l.color).map((v) => Math.min(255, Math.round(v * lightGain * k)));
  return `rgb(${r}, ${g}, ${b})`;
}

// solid returns a furniture-sized canvas of one color, for a mask.
function solid(makeCanvas, color) {
  const canvas = makeCanvas(64, 128);
  const ctx = canvas.getContext("2d");
  ctx.fillStyle = color;
  ctx.fillRect(0, 0, 64, 128);
  return canvas;
}

// tinted returns a canvas of the size of the image img, in the color color
// where img is opaque and transparent elsewhere.
function tinted(makeCanvas, img, color) {
  const canvas = makeCanvas(img.width, img.height);
  const ctx = canvas.getContext("2d");
  ctx.drawImage(img, 0, 0);
  ctx.globalCompositeOperation = "source-in";
  ctx.fillStyle = color;
  ctx.fillRect(0, 0, img.width, img.height);
  return canvas;
}

// maskOut and maskIn are the red values of a mask pixel that is out of the
// room and in it. The background (red 42) is out. White under the darkest
// shade of a side face (red 209) is in.
const maskOut = 48;
const maskIn = 200;

// roomMask returns the mask of room: a canvas that is opaque white where the
// screen shows the floor, the faces of the walls, and the furniture of
// room, and transparent elsewhere. The canvas covers only the box
// { x, y, width, height } in pixels around the room, which it also returns.
// It paints the scene in the same order as drawScene, so a thing in front
// of the room hides the room. dogImage is the sprite of the dog. With the
// blur of createBlur, the mask gets the same blur as the scene, and its
// edges are partly transparent.
function roomMask(scene, room, dogImage, makeCanvas, blur) {
  const { width, height } = scene.screen;
  const white = solid(makeCanvas, "#ffffff");
  const black = solid(makeCanvas, "#000000");
  const dog = tinted(makeCanvas, dogImage, pieceInRoom(room, scene.dog) ? "#ffffff" : "#000000");
  const full = makeCanvas(width, height);
  const ctx = full.getContext("2d");
  drawScene(ctx, scene, null, {
    imageOf: (item) => {
      if (item === scene.dog) {
        return dog;
      }
      return item === room || (item.shape !== undefined && pieceInRoom(room, item)) ? white : black;
    },
    spansOf: (item) => wallSpans(scene.camera, room, item),
    spanColor: "#ffffff",
    frameColor: "#000000",
    blur,
  });
  // Map the red of each pixel to the alpha of the mask: the background and
  // black are out, and white is in, also under the shade of a side face. A
  // blurred edge between the two is partly in. The dark top line of a wall
  // is mostly out.
  const img = ctx.getImageData(0, 0, width, height);
  const d = img.data;
  let minX = width;
  let minY = height;
  let maxX = -1;
  let maxY = -1;
  for (let i = 0; i < d.length; i += 4) {
    const alpha = Math.round(255 * Math.min(1, Math.max(0, (d[i] - maskOut) / (maskIn - maskOut))));
    const inside = alpha > 0;
    d[i + 3] = alpha;
    d[i] = 255;
    d[i + 1] = 255;
    d[i + 2] = 255;
    if (inside) {
      const x = (i / 4) % width;
      const y = Math.floor(i / 4 / width);
      minX = Math.min(minX, x);
      maxX = Math.max(maxX, x);
      minY = Math.min(minY, y);
      maxY = Math.max(maxY, y);
    }
  }
  if (maxX < 0) {
    return { mask: makeCanvas(1, 1), box: { x: 0, y: 0, width: 1, height: 1 } };
  }
  ctx.putImageData(img, 0, 0);
  const box = { x: minX, y: minY, width: maxX - minX + 1, height: maxY - minY + 1 };
  const mask = makeCanvas(box.width, box.height);
  mask.getContext("2d").drawImage(full, -box.x, -box.y);
  return { mask, box };
}

// lightStyle returns the gradient of the light of the item l on the
// plane at origin with the unit axes du and dv, in the local axes of that
// plane. The gradient is round around the foot of lightCenter of l.
function lightStyle(ctx, l, origin, du, dv) {
  const foot = planeFoot(lightCenter(l), origin, du, dv);
  const g = ctx.createRadialGradient(foot.x, foot.y, 0, foot.x, foot.y, gradientReach);
  for (let i = 0; i <= gradientStops; i++) {
    // More stops near the foot, where the light changes fastest.
    const at = (i / gradientStops) ** 2;
    g.addColorStop(at, lightColor(l, Math.hypot(foot.h, at * gradientReach)));
  }
  return g;
}

// lightFace fills the rectangles rects, each [x, y, w, h] in the local axes,
// of the plane at origin with the unit axes du and dv, with the light of l.
// On a vertical plane (dv is down), each rectangle is cut at faceCut of l,
// so that the part that l does not reach gets no light.
function lightFace(ctx, c, l, origin, du, dv, rects) {
  setFace(ctx, c, origin, du, dv);
  ctx.fillStyle = lightStyle(ctx, l, origin, du, dv);
  const cut = dv === down ? faceCut(l, origin.z) : 0;
  for (const [x, y, w, h] of rects) {
    const y0 = Math.max(y, cut);
    if (y + h > y0) {
      ctx.fillRect(x, y0, w, y + h - y0);
    }
  }
}

// noLight is the color of no light, for the multiply of the layer "lit".
const noLight = "rgb(0, 0, 0)";

// pointLight returns the color of the light of the item l at full fade at
// the point p in cm.
function pointLight(l, p) {
  return strengthColor(l, pointStrength(l, 1, p));
}

// fillCylinder fills the outline of the cylinder p, as drawCylinder paints
// it, with color.
function fillCylinder(ctx, c, p, color) {
  const rx = c.scale * p.r;
  const ry = c.scale * p.r * Math.sin((c.elevation_deg * Math.PI) / 180);
  const bottom = project(c, { x: p.cx, y: p.cy, z: 0 });
  const top = project(c, { x: p.cx, y: p.cy, z: p.h });
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.fillStyle = color;
  ctx.beginPath();
  ctx.ellipse(bottom.x, bottom.y, rx, ry, 0, 0, Math.PI);
  ctx.lineTo(top.x - rx, top.y);
  ctx.lineTo(top.x + rx, top.y);
  ctx.closePath();
  ctx.fill();
  ctx.beginPath();
  ctx.ellipse(top.x, top.y, rx, ry, 0, 0, 2 * Math.PI);
  ctx.fill();
}

// lightField returns a canvas with the tinted light of the item l on each
// face of room: the floor, the parts of the walls, doors, and windows that
// face the room, and the faces of its boxes, in the draw order. A cylinder
// and the dog get one light, of the top center and of the center. Each
// other pixel gets the light far from the item. dogImage is the sprite of
// the dog. The optional blur of createBlur blurs each part as drawScene
// does.
function lightField(scene, l, room, dogImage, makeCanvas, blur) {
  const c = scene.camera;
  const { width, height } = scene.screen;
  const field = makeCanvas(width, height);
  const ctx = field.getContext("2d");
  // A light that reaches the top of the walls gives its far light to each
  // other pixel. The bar faces down, so its other pixels get no light.
  ctx.fillStyle = reaches(l, scene.wall_height) ? lightColor(l, gradientReach) : noLight;
  ctx.fillRect(0, 0, width, height);
  const ex = { x: 1, y: 0, z: 0 };
  const ey = { x: 0, y: 1, z: 0 };
  const floor = { x: 0, y: 0, z: 0 };
  paintPart(ctx, c, blur, floorPart(c, [room.polygon]), (ctx) => {
    setFace(ctx, c, floor, ex, ey);
    ctx.beginPath();
    room.polygon.forEach(([x, y], i) => (i === 0 ? ctx.moveTo(x, y) : ctx.lineTo(x, y)));
    ctx.closePath();
    ctx.fillStyle = lightStyle(ctx, l, floor, ex, ey);
    ctx.fill();
  });
  for (const t of drawOrder(scene)) {
    const p = t.item;
    if (t.kind === "dog") {
      if (pieceInRoom(room, p)) {
        const r = spriteRect(c, p);
        const color = pointLight(l, { x: p.x + p.w / 2, y: p.y + p.d / 2, z: p.h / 2 });
        paintPart(ctx, c, blur, thingPart(c, t), (ctx) => {
          ctx.setTransform(1, 0, 0, 1, 0, 0);
          ctx.drawImage(tinted(makeCanvas, dogImage, color), r.x, r.y, r.size, r.size);
        });
      }
      continue;
    }
    if (t.kind === "furniture") {
      if (p.shape === "cylinder" && pieceInRoom(room, p)) {
        paintPart(ctx, c, blur, thingPart(c, t), (ctx) => fillCylinder(ctx, c, p, pointLight(l, { x: p.cx, y: p.cy, z: p.h })));
      } else if (p.shape === "box" && pieceInRoom(room, p)) {
        paintPart(ctx, c, blur, thingPart(c, t), (ctx) => {
          if (reaches(l, p.h)) {
            lightFace(ctx, c, l, { x: p.x, y: p.y, z: p.h }, ex, ey, [[0, 0, p.w, p.d]]);
          }
          lightFace(ctx, c, l, { x: p.x, y: p.y + p.d, z: p.h }, ex, down, [[0, 0, p.w, p.h]]);
          lightFace(ctx, c, l, { x: p.x + p.w, y: p.y + p.d, z: p.h }, { x: 0, y: -1, z: 0 }, down, [[0, 0, p.d, p.h]]);
        });
      }
      continue;
    }
    const spans = wallSpans(c, room, p);
    const top = t.kind === "wall" || t.kind === "railing" ? p.height : openingTop(scene, p);
    const bottom = p.bottom ?? 0;
    if (spans.length === 0 || top <= bottom) {
      continue;
    }
    const len = Math.hypot(p.x2 - p.x1, p.y2 - p.y1);
    const du = { x: (p.x2 - p.x1) / len, y: (p.y2 - p.y1) / len, z: 0 };
    paintPart(ctx, c, blur, thingPart(c, t), (ctx) =>
      lightFace(ctx, c, l, { x: p.x1, y: p.y1, z: top }, du, down, spans.map(([from, to]) => [from, 0, to - from, top - bottom])),
    );
  }
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  return field;
}

// buildLightLayers returns, for each light of lights in order, the two
// canvases that drawLights and drawNight use, and the box
// { x, y, width, height } in pixels that they cover: dim, the scene of base
// on the room of the light under night at the alpha darkOn, and lit, the
// scene of base on that room, tinted by the light. Each canvas covers only
// the box around the room, to save memory. lights is a list of light items
// or fixed lights of scene, the light items by default. base is a canvas
// that drawScene painted, and images maps each texture name to a decoded
// image. makeCanvas(width, height) returns a new canvas. The optional blur
// of createBlur blurs the mask and the light as drawScene blurs the scene,
// so the light on the room gets the blur of the things that it lies on.
export function buildLightLayers(scene, base, images, makeCanvas, blur, lights = scene.lights) {
  const dogImage = images.get(scene.dog.texture);
  // Two lights in one room share the mask of the room.
  const masks = new Map();
  return lights.map((light) => {
    const room = scene.rooms.find((r) => r.name === light.room);
    if (!masks.has(room.name)) {
      masks.set(room.name, roomMask(scene, room, dogImage, makeCanvas, blur));
    }
    const { mask, box } = masks.get(room.name);

    const dim = makeCanvas(box.width, box.height);
    const dctx = dim.getContext("2d");
    dctx.drawImage(base, -box.x, -box.y);
    dctx.globalAlpha = darkOn;
    dctx.fillStyle = night;
    dctx.fillRect(0, 0, box.width, box.height);
    dctx.globalAlpha = 1;
    dctx.globalCompositeOperation = "destination-in";
    dctx.drawImage(mask, 0, 0);

    const lit = makeCanvas(box.width, box.height);
    const lctx = lit.getContext("2d");
    lctx.drawImage(base, -box.x, -box.y);
    lctx.globalCompositeOperation = "multiply";
    lctx.drawImage(lightField(scene, light, room, dogImage, makeCanvas, blur), -box.x, -box.y);
    lctx.globalCompositeOperation = "destination-in";
    lctx.drawImage(mask, 0, 0);
    return { dim, lit, box };
  });
}

// paintLayers paints on ctx the layers of buildLightLayers with the alpha of
// layerAlpha for each level of levels, in order: first every dim layer,
// then every lit layer with "lighter". So a dim layer never covers the lit
// layer of another light in the same room. The optional shares holds a
// factor of the alpha of each lit layer, 1 by default.
function paintLayers(ctx, layers, levels, shares = levels.map(() => 1)) {
  for (const pass of ["dim", "lit"]) {
    layers.forEach((layer, i) => {
      if (levels[i] > 0) {
        ctx.save();
        // From the dark layer at darkOff toward darkOn, by the level.
        ctx.globalAlpha = layerAlpha(levels[i]);
        if (pass === "lit") {
          ctx.globalAlpha *= shares[i];
          ctx.globalCompositeOperation = "lighter";
        }
        ctx.drawImage(layer[pass], layer.box.x, layer.box.y);
        ctx.restore();
      }
    });
  }
}

// drawNight paints, once, the dark layer and the light of the fixed lights
// over a scene that drawScene painted on ctx: the whole scene is dark, and
// each fixed light that is on lights its room at full strength. A fixed
// light never changes, so each frame copies this canvas. Then it paints the
// lamp of each fixed light at fixedLevel, except a lamp that underLayers
// finds: buildLampLayer paints that one. base is the canvas of
// drawScene, and itemLayers are the layers of the light items of
// buildLightLayers. The other arguments are those of buildLightLayers.
export function drawNight(ctx, scene, base, itemLayers, images, makeCanvas, blur) {
  const { width, height } = scene.screen;
  const fixed = litFixedLights(scene);
  const layers = buildLightLayers(scene, base, images, makeCanvas, blur, fixed);
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.drawImage(base, 0, 0);
  ctx.save();
  ctx.globalAlpha = darkOff;
  ctx.fillStyle = night;
  ctx.fillRect(0, 0, width, height);
  ctx.restore();
  const lights = [...scene.lights, ...fixed];
  paintLayers(ctx, layers, fixed.map(fixedLevel), fixed.map((f) => roomShare(lights, f)));
  for (const f of scene.fixed_lights ?? []) {
    if (!underLayers(scene.camera, f, itemLayers)) {
      drawFixedLamp(ctx, scene.camera, f, images);
    }
  }
  ctx.setTransform(1, 0, 0, 1, 0, 0);
}

// drawFixedLamp paints the lamp of the fixed light f at fixedLevel: a round
// lamp, or the bar. It adds the glow to glowCtx, ctx by default.
function drawFixedLamp(ctx, c, f, images, glowCtx = ctx) {
  const draw = f.kind === "bar" ? drawBar : drawLamp;
  draw(ctx, c, f, images.get(f.texture), fixedLevel(f), glowCtx);
}

// drawLamp paints the round lamp l as its texture img on its disc on the
// ceiling, with the glow of the brightness level in the tint of its color.
// The lamp and its glow get the blur of the distance of the lamp to the
// focus plane.
function drawLamp(ctx, c, l, img, level, glowCtx = ctx) {
  const radius = blurRadius(focusDistance(c, l));
  ctx.save();
  if (radius > 0) {
    ctx.filter = `blur(${radius}px)`;
  }
  setFace(ctx, c, { x: l.x - l.r, y: l.y - l.r, z: l.z }, { x: 1, y: 0, z: 0 }, { x: 0, y: 1, z: 0 });
  ctx.save();
  ctx.beginPath();
  ctx.arc(l.r, l.r, l.r, 0, 2 * Math.PI);
  ctx.clip();
  ctx.drawImage(img, 0, 0, 2 * l.r, 2 * l.r);
  // A lamp that is off is grey; a lamp that is on has the tint of its color.
  ctx.fillStyle = `rgba(40, 36, 50, ${0.45 * (1 - level)})`;
  ctx.fill();
  if (level > 0) {
    ctx.globalCompositeOperation = "lighter";
    ctx.fillStyle = glowColor(l, 1, 0.55 * level);
    ctx.fill();
  }
  ctx.restore();
  if (level > 0) {
    drawGlow(glowCtx, project(c, l), c.scale * l.r * glowRadius, l, level, radius);
  }
  ctx.restore();
}

// drawGlow adds the round glow of the light l at the brightness level to
// ctx, with the radius glow in pixels around the pixel p, and the blur
// radius blur in pixels.
function drawGlow(ctx, p, glow, l, level, blur) {
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.save();
  if (blur > 0) {
    ctx.filter = `blur(${blur}px)`;
  }
  ctx.globalCompositeOperation = "lighter";
  ctx.globalAlpha = level;
  const g = ctx.createRadialGradient(p.x, p.y, 0, p.x, p.y, glow);
  g.addColorStop(0, glowColor(l, 1, 0.9));
  g.addColorStop(0.25, glowColor(l, 0.9, 0.45));
  g.addColorStop(1, glowColor(l, 0.6, 0));
  ctx.fillStyle = g;
  ctx.fillRect(p.x - glow, p.y - glow, 2 * glow, 2 * glow);
  ctx.restore();
}

// barHeight is the thickness in cm of the box of a bar, above its height z.
const barHeight = 3;

// drawBar paints the bar l as a box of its texture img, from its height z
// up by barHeight, over the desk. A bar that is on glows below its center.
// The bar and its glow get the blur of the distance of its center to the
// focus plane.
function drawBar(ctx, c, l, img, level, glowCtx = ctx) {
  const center = lightCenter(l);
  const radius = blurRadius(focusDistance(c, center));
  ctx.save();
  if (radius > 0) {
    ctx.filter = `blur(${radius}px)`;
  }
  drawBox(ctx, c, { x: l.x, y: l.y, w: l.w, d: l.d, h: l.z + barHeight }, img, l.z);
  if (level > 0) {
    drawGlow(glowCtx, project(c, center), (c.scale * l.w) / 2, l, 0.6 * level, radius);
  }
  ctx.restore();
}

// lampBox returns the box { x, y, width, height } in pixels that the lamp
// of the fixed light f and its glow cover, with the margin of the blur.
function lampBox(c, f) {
  const p = project(c, lightCenter(f));
  const radius = (f.kind === "bar" ? (c.scale * f.w) / 2 : c.scale * f.r * glowRadius) + blurMargin;
  return { x: p.x - radius, y: p.y - radius, width: 2 * radius, height: 2 * radius };
}

// overlaps reports whether the boxes a and b, each { x, y, width, height },
// overlap.
function overlaps(a, b) {
  return a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height;
}

// underLayers reports whether the lamp box of the fixed light f overlaps
// the box of one of the layers of the light items. Such a layer covers the
// lamp, so the lamp is painted after the layers in every frame.
function underLayers(c, f, itemLayers) {
  return itemLayers.some((layer) => overlaps(lampBox(c, f), layer.box));
}

// buildLampLayer returns two canvases with the lamps of the fixed lights
// that underLayers finds, painted once at fixedLevel, and the box
// { x, y, width, height } in pixels that they cover: the box around those
// lamps. lamps holds the lamps, and glows their glows. Each frame copies
// lamps, then adds glows with "lighter", over the layers of the light
// items, so the layers never cover a lamp. A glow is light, so it is added
// as drawLamp adds it. The arguments are those of drawNight.
export function buildLampLayer(scene, itemLayers, images, makeCanvas) {
  const c = scene.camera;
  const { width, height } = scene.screen;
  const covered = (scene.fixed_lights ?? []).filter((f) => underLayers(c, f, itemLayers));
  if (covered.length === 0) {
    return { lamps: makeCanvas(1, 1), glows: makeCanvas(1, 1), box: { x: 0, y: 0, width: 1, height: 1 } };
  }
  const full = makeCanvas(width, height);
  const fullGlows = makeCanvas(width, height);
  const ctx = full.getContext("2d");
  for (const f of covered) {
    drawFixedLamp(ctx, c, f, images, fullGlows.getContext("2d"));
  }
  const boxes = covered.map((f) => lampBox(c, f));
  const x = Math.max(0, Math.floor(Math.min(...boxes.map((b) => b.x))));
  const y = Math.max(0, Math.floor(Math.min(...boxes.map((b) => b.y))));
  const right = Math.min(width, Math.ceil(Math.max(...boxes.map((b) => b.x + b.width))));
  const bottom = Math.min(height, Math.ceil(Math.max(...boxes.map((b) => b.y + b.height))));
  const box = { x, y, width: Math.max(1, right - x), height: Math.max(1, bottom - y) };
  const crop = (canvas) => {
    const part = makeCanvas(box.width, box.height);
    part.getContext("2d").drawImage(canvas, -box.x, -box.y);
    return part;
  };
  return { lamps: crop(full), glows: crop(fullGlows), box };
}

// drawLights paints the light items over a canvas that drawNight painted on
// ctx, and then the lamps: lampLayer of buildLampLayer, then the light
// items. layers comes from
// buildLightLayers, and levels holds the brightness of each light item of
// scene in order, from 0 (off) to 1 (on). A light item that is on lights its
// room and glows. The layers hold the light at full fade, painted with the
// alpha of layerAlpha for the level, and with roomShare among the light
// items and the fixed lights that are on.
export function drawLights(ctx, scene, layers, levels, images, lampLayer) {
  const c = scene.camera;
  const lights = [...scene.lights, ...litFixedLights(scene)];
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  paintLayers(ctx, layers, levels, scene.lights.map((l) => roomShare(lights, l)));
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.drawImage(lampLayer.lamps, lampLayer.box.x, lampLayer.box.y);
  ctx.save();
  ctx.globalCompositeOperation = "lighter";
  ctx.drawImage(lampLayer.glows, lampLayer.box.x, lampLayer.box.y);
  ctx.restore();
  scene.lights.forEach((l, i) => drawLamp(ctx, c, l, images.get(l.texture), levels[i]));
  ctx.setTransform(1, 0, 0, 1, 0, 0);
}
