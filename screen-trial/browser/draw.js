// The painting of the room scene of candidate A with Canvas 2D. Each plane
// of the scene gets the affine matrix of faceMatrix, so a texture lies on
// the plane with no distortion. drawScene paints the floors first, then each
// thing in the order of drawOrder.

import { drawOrder, faceMatrix, openingTop, project } from "./scene.js";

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

// drawWindow paints the window o: the glass texture from its bottom to its
// top, in a white frame.
function drawWindow(ctx, c, o, img) {
  const height = o.top - o.bottom;
  const { len } = lineFrame(ctx, c, o, o.top);
  ctx.beginPath();
  ctx.rect(0, 0, len, height);
  fillTiles(ctx, img);
  ctx.strokeStyle = "#f4efe6";
  ctx.lineWidth = 4;
  ctx.strokeRect(0, 0, len, height);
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

// drawSprite paints the sprite img of p upright, as a picture that faces the
// camera, with its bottom at the center of the footprint of p. The sprite is
// as wide as the longer side of the footprint.
function drawSprite(ctx, c, p, img) {
  const size = c.scale * Math.max(p.w, p.d);
  const foot = project(c, { x: p.x + p.w / 2, y: p.y + p.d / 2, z: 0 });
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.drawImage(img, foot.x - size / 2, foot.y - size * 0.85, size, size);
}

// drawScene paints the whole scene on ctx, a 2D context of a canvas of the
// size of scene.screen. images maps each texture name to a decoded image.
export function drawScene(ctx, scene, images) {
  const c = scene.camera;
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.imageSmoothingEnabled = false;
  ctx.fillStyle = background;
  ctx.fillRect(0, 0, scene.screen.width, scene.screen.height);
  for (const f of [...scene.base_floors, ...scene.rooms]) {
    drawFloor(ctx, c, f.polygon, images.get(f.texture));
  }
  for (const t of drawOrder(scene)) {
    const img = images.get(t.item.texture);
    switch (t.kind) {
      case "wall":
      case "railing":
        drawWall(ctx, c, t.item, img);
        break;
      case "door":
        drawDoor(ctx, c, scene, t.item, img);
        break;
      case "window":
        drawWindow(ctx, c, t.item, img);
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
  for (const list of [scene.base_floors, scene.rooms, scene.walls, scene.doors, scene.windows, scene.furniture, scene.railings, [scene.dog]]) {
    for (const item of list) {
      names.add(item.texture);
    }
  }
  return [...names];
}
