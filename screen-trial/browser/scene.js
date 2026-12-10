// The geometry of the room scene of candidate A. The functions here take the
// scene of ../art/scene.json and return numbers and lists, with no canvas, so
// that the Node tests run them. draw.js paints what they return.
//
// Every length is in cm, as in scene.json. The projection is the formula of
// ../art/README.md: the camera looks from the lower right corner, and a
// larger w = x sin(a) + y cos(a) is nearer to the camera.

// eps is the distance in cm under which two lines of the plan touch.
const eps = 0.01;

// camera returns the numbers of the projection of the camera c of scene.json.
function camera(c) {
  const a = (c.azimuth_deg * Math.PI) / 180;
  const e = (c.elevation_deg * Math.PI) / 180;
  return {
    cosA: Math.cos(a),
    sinA: Math.sin(a),
    sinE: Math.sin(e),
    cosE: Math.cos(e),
    s: c.scale,
    ox: c.origin.x,
    oy: c.origin.y,
  };
}

// project returns the pixel { x, y } of the point { x, y, z } in cm for the
// camera c of scene.json.
export function project(c, p) {
  const k = camera(c);
  const u = p.x * k.cosA - p.y * k.sinA;
  const w = p.x * k.sinA + p.y * k.cosA;
  const v = w * k.sinE - p.z * k.cosE;
  return { x: k.ox + k.s * u, y: k.oy + k.s * v };
}

// faceMatrix returns the affine matrix [a, b, c, d, e, f] of a plane of the
// scene, in the order of CanvasRenderingContext2D.setTransform. The plane
// starts at the point origin, and its local axes are the vectors du and dv in
// cm. A point (i, j) of the plane is origin + i du + j dv, and the matrix
// maps (i, j) to its pixel. An orthogonal projection maps every plane in
// this way, so a texture drawn with this matrix lies exactly on the plane.
export function faceMatrix(c, origin, du, dv) {
  const k = camera(c);
  const linear = (d) => [
    k.s * (d.x * k.cosA - d.y * k.sinA),
    k.s * ((d.x * k.sinA + d.y * k.cosA) * k.sinE - d.z * k.cosE),
  ];
  const o = project(c, origin);
  return [...linear(du), ...linear(dv), o.x, o.y];
}

// depth returns w of the point { x, y }: a larger w is nearer to the camera.
export function depth(c, p) {
  const k = camera(c);
  return p.x * k.sinA + p.y * k.cosA;
}

// lineBox returns the footprint of a line from (x1, y1) to (x2, y2).
function lineBox(l) {
  return {
    minX: Math.min(l.x1, l.x2),
    maxX: Math.max(l.x1, l.x2),
    minY: Math.min(l.y1, l.y2),
    maxY: Math.max(l.y1, l.y2),
  };
}

// pieceBox returns the footprint of a piece of furniture or of the dog.
function pieceBox(p) {
  if (p.shape === "cylinder") {
    return { minX: p.cx - p.r, maxX: p.cx + p.r, minY: p.cy - p.r, maxY: p.cy + p.r };
  }
  return { minX: p.x, maxX: p.x + p.w, minY: p.y, maxY: p.y + p.d };
}

// onLine reports whether the opening o lies on the wall l.
function onLine(o, l) {
  const b = lineBox(l);
  const ob = lineBox(o);
  const vertical = Math.abs(l.x1 - l.x2) < eps;
  if (vertical) {
    return Math.abs(ob.minX - b.minX) < eps && Math.abs(ob.maxX - b.minX) < eps && ob.minY >= b.minY - eps && ob.maxY <= b.maxY + eps;
  }
  return Math.abs(ob.minY - b.minY) < eps && Math.abs(ob.maxY - b.minY) < eps && ob.minX >= b.minX - eps && ob.maxX <= b.maxX + eps;
}

// openingTop returns the top in cm to which a screen draws the opening o: the
// top of o, but at most the height of the wall that o lies on. An opening on
// an absent wall keeps its top.
export function openingTop(scene, o) {
  const wall = scene.walls.find((l) => onLine(o, l));
  return wall ? Math.min(o.top, wall.height) : o.top;
}

// The layers of the things that share a line of the plan: an opening is
// drawn after the wall that it lies on.
const layerWall = 0;
const layerOpening = 1;

// things returns every thing of the scene that stands on the floor, in the
// order of scene.json. Each thing has its kind, its name, its footprint box,
// its height in cm, its layer, and the item of scene.json.
export function things(scene) {
  const list = [];
  for (const l of scene.walls) {
    list.push({ kind: "wall", name: l.name, box: lineBox(l), height: l.height, layer: layerWall, item: l });
  }
  for (const l of scene.railings) {
    list.push({ kind: "railing", name: l.name, box: lineBox(l), height: l.height, layer: layerWall, item: l });
  }
  for (const o of scene.doors) {
    list.push({ kind: "door", name: o.name, box: lineBox(o), height: openingTop(scene, o), layer: layerOpening, item: o });
  }
  for (const o of scene.windows) {
    list.push({ kind: "window", name: o.name, box: lineBox(o), height: openingTop(scene, o), layer: layerOpening, item: o });
  }
  for (const p of scene.furniture) {
    list.push({ kind: "furniture", name: p.name, box: pieceBox(p), height: p.h, layer: layerWall, item: p });
  }
  list.push({ kind: "dog", name: scene.dog.name, box: pieceBox(scene.dog), height: scene.dog.h, layer: layerWall, item: scene.dog });
  return list;
}

// spriteRect returns the square in pixels { x, y, size } of the sprite of the
// piece p: a picture that faces the camera, as wide as the longer side of the
// footprint of p, with its lower part at the center of that footprint.
export function spriteRect(c, p) {
  const size = c.scale * Math.max(p.w, p.d);
  const foot = project(c, { x: p.x + p.w / 2, y: p.y + p.d / 2, z: 0 });
  return { x: foot.x - size / 2, y: foot.y - size * 0.85, size };
}

// screenBox returns the box in pixels that the thing t covers on the screen.
// The box of the dog also holds its sprite.
export function screenBox(c, t) {
  const b = t.box;
  let minX = Infinity;
  let maxX = -Infinity;
  let minY = Infinity;
  let maxY = -Infinity;
  for (const x of [b.minX, b.maxX]) {
    for (const y of [b.minY, b.maxY]) {
      for (const z of [0, t.height]) {
        const p = project(c, { x, y, z });
        minX = Math.min(minX, p.x);
        maxX = Math.max(maxX, p.x);
        minY = Math.min(minY, p.y);
        maxY = Math.max(maxY, p.y);
      }
    }
  }
  if (t.kind === "dog") {
    const r = spriteRect(c, t.item);
    minX = Math.min(minX, r.x);
    maxX = Math.max(maxX, r.x + r.size);
    minY = Math.min(minY, r.y);
    maxY = Math.max(maxY, r.y + r.size);
  }
  return { minX, maxX, minY, maxY };
}

// overlap reports whether the pixel boxes p and q share an area.
function overlap(p, q) {
  return p.minX < q.maxX && q.minX < p.maxX && p.minY < q.maxY && q.minY < p.maxY;
}

// center returns the center of the footprint box b.
function center(b) {
  return { x: (b.minX + b.maxX) / 2, y: (b.minY + b.maxY) / 2 };
}

// behind reports whether the thing a is behind the thing b, so that a screen
// draws a first. The camera looks from the side of the larger x and the
// larger y. So a is behind b when the whole footprint of a has a smaller x,
// or a smaller y, than the footprint of b. Two things on the same line of
// the plan follow their layers: an opening is in front of its wall. Two
// footprints that overlap follow the depth of their centers.
export function behind(c, a, b) {
  const ab = a.box;
  const bb = b.box;
  const aFirst = ab.maxX <= bb.minX + eps || ab.maxY <= bb.minY + eps;
  const bFirst = bb.maxX <= ab.minX + eps || bb.maxY <= ab.minY + eps;
  if (aFirst && !bFirst) {
    return true;
  }
  if (bFirst && !aFirst) {
    return false;
  }
  if (aFirst && bFirst && a.layer !== b.layer) {
    return a.layer < b.layer;
  }
  if (aFirst && bFirst) {
    return false;
  }
  return depth(c, center(ab)) < depth(c, center(bb));
}

// drawOrder returns the things of the scene in the order in which a screen
// draws them: each thing after every thing behind it that it overlaps on the
// screen. Among the things that are free to go next, the farthest goes
// first. The floors are not in the list: a screen draws them before it.
export function drawOrder(scene) {
  const c = scene.camera;
  const list = things(scene);
  const boxes = list.map((t) => screenBox(c, t));
  const before = list.map(() => new Set());
  for (let i = 0; i < list.length; i++) {
    for (let j = 0; j < list.length; j++) {
      if (i !== j && overlap(boxes[i], boxes[j]) && behind(c, list[i], list[j])) {
        before[j].add(i);
      }
    }
  }
  const order = [];
  const done = new Set();
  const far = (t) => depth(c, center(t.box));
  while (order.length < list.length) {
    let next = -1;
    let fallback = -1;
    for (let i = 0; i < list.length; i++) {
      if (done.has(i)) {
        continue;
      }
      if (fallback < 0 || far(list[i]) < far(list[fallback])) {
        fallback = i;
      }
      const free = [...before[i]].every((k) => done.has(k));
      if (free && (next < 0 || far(list[i]) < far(list[next]))) {
        next = i;
      }
    }
    // A cycle of "behind" has no free thing. Then the farthest goes first.
    const pick = next >= 0 ? next : fallback;
    done.add(pick);
    order.push(list[pick]);
  }
  return order;
}
