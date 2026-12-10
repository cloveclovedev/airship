// The painting of the room scene of candidate A with Canvas 2D. Each plane
// of the scene gets the affine matrix of faceMatrix, so a texture lies on
// the plane with no distortion. drawScene paints the floors first, then each
// thing in the order of drawOrder. drawLights paints the light of each light
// item over the scene.

import { falloff, pieceInRoom, planeFoot, wallSpans } from "./light.js";
import { drawOrder, faceMatrix, openingTop, project, spriteRect } from "./scene.js";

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
function drawBox(ctx, c, p, img) {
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
  setFace(ctx, c, { x: p.x, y: p.y + p.d, z: p.h }, { x: 1, y: 0, z: 0 }, down);
  paint(p.w, p.h, 64);
  shade(ctx, p.w, p.h, shadeAlongX);
  setFace(ctx, c, { x: p.x + p.w, y: p.y + p.d, z: p.h }, { x: 0, y: -1, z: 0 }, down);
  paint(p.d, p.h, 64);
  shade(ctx, p.d, p.h, shadeAlongY);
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
// windows.
export function drawScene(ctx, scene, images, paint = {}) {
  const c = scene.camera;
  const imageOf = paint.imageOf ?? ((item) => images.get(item.texture));
  const spansOf = paint.spansOf ?? (() => []);
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.imageSmoothingEnabled = false;
  ctx.fillStyle = background;
  ctx.fillRect(0, 0, scene.screen.width, scene.screen.height);
  for (const f of [...scene.base_floors, ...scene.rooms]) {
    drawFloor(ctx, c, f.polygon, imageOf(f));
  }
  for (const t of drawOrder(scene)) {
    const img = imageOf(t.item);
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
  ctx.setTransform(1, 0, 0, 1, 0, 0);
}

// textureNames returns each texture name that scene uses, once.
export function textureNames(scene) {
  const names = new Set();
  for (const list of [scene.base_floors, scene.rooms, scene.walls, scene.doors, scene.windows, scene.furniture, scene.railings, [scene.dog], scene.lights]) {
    for (const item of list) {
      names.add(item.texture);
    }
  }
  return [...names];
}

// The look of the light. A room with a light item gets night over it, as
// the alpha darkOff while the light is off and darkOn while it is on. A
// light that is on adds its room again, tinted warm by falloff and
// lightGain: each face of the room gets the light of its distance to the
// item.
const darkOff = 0.72;
const darkOn = 0.25;
const night = "#0b0a18";
const warm = [255, 214, 158];
// lightGain is the strength of the warm light at full falloff.
const lightGain = 0.7;
// gradientReach is the radius in cm of the gradient of the light on one
// plane, and gradientStops the number of its color stops.
const gradientReach = 600;
const gradientStops = 16;
// glowRadius is the radius of the glow around an item, in item radii.
const glowRadius = 6;

// warmColor returns the warm color at the strength k from 0 to 1.
function warmColor(k, alpha = 1) {
  const [r, g, b] = warm.map((v) => Math.round(v * k));
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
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

// roomMask returns the mask of room: a canvas that is opaque white where the
// screen shows the floor, the faces of the walls, and the furniture of
// room, and transparent elsewhere. The canvas covers only the box
// { x, y, width, height } in pixels around the room, which it also returns.
// It paints the scene in the same order as drawScene, so a thing in front
// of the room hides the room. dogImage is the sprite of the dog.
function roomMask(scene, room, dogImage, makeCanvas) {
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
  });
  // Keep each pixel that is more white than black, so the shade of a side
  // face stays in the room. The dark top line of a wall stays out, except
  // the half of the line that the parts of the room paint over.
  const img = ctx.getImageData(0, 0, width, height);
  const d = img.data;
  let minX = width;
  let minY = height;
  let maxX = -1;
  let maxY = -1;
  for (let i = 0; i < d.length; i += 4) {
    const inside = d[i] >= 128;
    d[i + 3] = inside ? 255 : 0;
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

// lightStyle returns the gradient of the warm light of the item l on the
// plane at origin with the unit axes du and dv, in the local axes of that
// plane.
function lightStyle(ctx, l, origin, du, dv) {
  const foot = planeFoot(l, origin, du, dv);
  const g = ctx.createRadialGradient(foot.x, foot.y, 0, foot.x, foot.y, gradientReach);
  for (let i = 0; i <= gradientStops; i++) {
    // More stops near the foot, where the light changes fastest.
    const at = (i / gradientStops) ** 2;
    g.addColorStop(at, warmColor(lightGain * falloff(Math.hypot(foot.h, at * gradientReach))));
  }
  return g;
}

// lightFace fills the rectangles rects, each [x, y, w, h] in the local axes,
// of the plane at origin with the unit axes du and dv, with the light of l.
function lightFace(ctx, c, l, origin, du, dv, rects) {
  setFace(ctx, c, origin, du, dv);
  ctx.fillStyle = lightStyle(ctx, l, origin, du, dv);
  for (const r of rects) {
    ctx.fillRect(...r);
  }
}

// pointLight returns the warm color of the light of the item l at the
// point p in cm.
function pointLight(l, p) {
  return warmColor(lightGain * falloff(Math.hypot(p.x - l.x, p.y - l.y, p.z - l.z)));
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

// lightField returns a canvas with the warm light of the item l on each
// face of room: the floor, the parts of the walls, doors, and windows that
// face the room, and the faces of its boxes, in the draw order. A cylinder
// and the dog get one light, of the top center and of the center. Each
// other pixel gets the light far from the item. dogImage is the sprite of
// the dog.
function lightField(scene, l, room, dogImage, makeCanvas) {
  const c = scene.camera;
  const { width, height } = scene.screen;
  const field = makeCanvas(width, height);
  const ctx = field.getContext("2d");
  ctx.fillStyle = warmColor(lightGain * falloff(gradientReach));
  ctx.fillRect(0, 0, width, height);
  const ex = { x: 1, y: 0, z: 0 };
  const ey = { x: 0, y: 1, z: 0 };
  const floor = { x: 0, y: 0, z: 0 };
  setFace(ctx, c, floor, ex, ey);
  ctx.beginPath();
  room.polygon.forEach(([x, y], i) => (i === 0 ? ctx.moveTo(x, y) : ctx.lineTo(x, y)));
  ctx.closePath();
  ctx.fillStyle = lightStyle(ctx, l, floor, ex, ey);
  ctx.fill();
  for (const t of drawOrder(scene)) {
    const p = t.item;
    if (t.kind === "dog") {
      if (pieceInRoom(room, p)) {
        const r = spriteRect(c, p);
        const color = pointLight(l, { x: p.x + p.w / 2, y: p.y + p.d / 2, z: p.h / 2 });
        ctx.setTransform(1, 0, 0, 1, 0, 0);
        ctx.drawImage(tinted(makeCanvas, dogImage, color), r.x, r.y, r.size, r.size);
      }
      continue;
    }
    if (t.kind === "furniture") {
      if (p.shape === "cylinder" && pieceInRoom(room, p)) {
        fillCylinder(ctx, c, p, pointLight(l, { x: p.cx, y: p.cy, z: p.h }));
      } else if (p.shape === "box" && pieceInRoom(room, p)) {
        lightFace(ctx, c, l, { x: p.x, y: p.y, z: p.h }, ex, ey, [[0, 0, p.w, p.d]]);
        lightFace(ctx, c, l, { x: p.x, y: p.y + p.d, z: p.h }, ex, down, [[0, 0, p.w, p.h]]);
        lightFace(ctx, c, l, { x: p.x + p.w, y: p.y + p.d, z: p.h }, { x: 0, y: -1, z: 0 }, down, [[0, 0, p.d, p.h]]);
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
    lightFace(ctx, c, l, { x: p.x1, y: p.y1, z: top }, du, down, spans.map(([from, to]) => [from, 0, to - from, top - bottom]));
  }
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  return field;
}

// buildLightLayers returns, for each light of scene in order, the two
// canvases that drawLights uses, and the box { x, y, width, height } in
// pixels that they cover: dark, the night color on the room of the light,
// and lit, the scene of base on that room, tinted by the warm light. Each
// canvas covers only the box around the room, to save memory. base is a
// canvas that drawScene painted, and images maps each texture name to a
// decoded image. makeCanvas(width, height) returns a new canvas.
export function buildLightLayers(scene, base, images, makeCanvas) {
  const dogImage = images.get(scene.dog.texture);
  return scene.lights.map((light) => {
    const room = scene.rooms.find((r) => r.name === light.room);
    const { mask, box } = roomMask(scene, room, dogImage, makeCanvas);

    const dark = makeCanvas(box.width, box.height);
    const dctx = dark.getContext("2d");
    dctx.fillStyle = night;
    dctx.fillRect(0, 0, box.width, box.height);
    dctx.globalCompositeOperation = "destination-in";
    dctx.drawImage(mask, 0, 0);

    const lit = makeCanvas(box.width, box.height);
    const lctx = lit.getContext("2d");
    lctx.drawImage(base, -box.x, -box.y);
    lctx.globalCompositeOperation = "multiply";
    lctx.drawImage(lightField(scene, light, room, dogImage, makeCanvas), -box.x, -box.y);
    lctx.globalCompositeOperation = "destination-in";
    lctx.drawImage(mask, 0, 0);
    return { dark, lit, box };
  });
}

// drawLamp paints the light item l as its texture img on its disc on the
// ceiling, with the glow of the brightness level.
function drawLamp(ctx, c, l, img, level) {
  setFace(ctx, c, { x: l.x - l.r, y: l.y - l.r, z: l.z }, { x: 1, y: 0, z: 0 }, { x: 0, y: 1, z: 0 });
  ctx.save();
  ctx.beginPath();
  ctx.arc(l.r, l.r, l.r, 0, 2 * Math.PI);
  ctx.clip();
  ctx.drawImage(img, 0, 0, 2 * l.r, 2 * l.r);
  // An item that is off is grey; an item that is on is warm.
  ctx.fillStyle = `rgba(40, 36, 50, ${0.45 * (1 - level)})`;
  ctx.fill();
  if (level > 0) {
    ctx.globalCompositeOperation = "lighter";
    ctx.fillStyle = warmColor(1, 0.55 * level);
    ctx.fill();
  }
  ctx.restore();
  if (level > 0) {
    const p = project(c, l);
    const radius = c.scale * l.r * glowRadius;
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.save();
    ctx.globalCompositeOperation = "lighter";
    ctx.globalAlpha = level;
    const g = ctx.createRadialGradient(p.x, p.y, 0, p.x, p.y, radius);
    g.addColorStop(0, warmColor(1, 0.9));
    g.addColorStop(0.25, warmColor(0.9, 0.45));
    g.addColorStop(1, warmColor(0.6, 0));
    ctx.fillStyle = g;
    ctx.fillRect(p.x - radius, p.y - radius, 2 * radius, 2 * radius);
    ctx.restore();
  }
}

// drawLights paints the light over a scene that drawScene painted on ctx.
// layers comes from buildLightLayers, and levels holds the brightness of
// each light of scene in order, from 0 (off) to 1 (on). A room with a light
// item is dark; a light that is on lights its room and glows.
export function drawLights(ctx, scene, layers, levels, images) {
  const c = scene.camera;
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  scene.lights.forEach((l, i) => {
    ctx.save();
    ctx.globalAlpha = darkOff + (darkOn - darkOff) * levels[i];
    ctx.drawImage(layers[i].dark, layers[i].box.x, layers[i].box.y);
    if (levels[i] > 0) {
      ctx.globalCompositeOperation = "lighter";
      ctx.globalAlpha = levels[i];
      ctx.drawImage(layers[i].lit, layers[i].box.x, layers[i].box.y);
    }
    ctx.restore();
  });
  scene.lights.forEach((l, i) => drawLamp(ctx, c, l, images.get(l.texture), levels[i]));
  ctx.setTransform(1, 0, 0, 1, 0, 0);
}
