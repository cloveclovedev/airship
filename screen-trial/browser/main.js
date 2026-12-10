// The start of the room scene page of candidate A. The page reads the shared
// scene and its textures from ../art/, then paints the scene once on a
// canvas that stays in memory, blurred by the depth of field. It paints the
// dark layer and the light of the fixed lights once over that scene, on a
// second canvas in memory, with the lamps of the fixed lights. Each frame
// copies the second canvas, paints the light of the light items over it,
// and then the lamps that the light of the light items covers. The page paints a frame only after a change, and while a
// light fades.

import { buildLampLayer, buildLightLayers, createBlur, drawLights, drawNight, drawScene, textureNames } from "./draw.js";
import { brightness, canvasPixel, clickLight, createLights, fading, lightAt, parseOptions, startToggling } from "./light.js";

// artURL is the address of the shared art, relative to this page.
const artURL = new URL("../art/", document.baseURI);

// loadImage returns the decoded image at url.
async function loadImage(url) {
  const img = new Image();
  img.src = url;
  await img.decode();
  return img;
}

async function start() {
  const res = await fetch(new URL("scene.json", artURL));
  if (!res.ok) {
    throw new Error(`GET scene.json: ${res.status}`);
  }
  const scene = await res.json();
  const names = textureNames(scene);
  const images = new Map(
    await Promise.all(names.map(async (name) => [name, await loadImage(new URL(`textures/${name}.png`, artURL))])),
  );
  const { width, height } = scene.screen;
  const makeCanvas = (w, h) => {
    const c = document.createElement("canvas");
    c.width = w;
    c.height = h;
    return c;
  };
  const base = makeCanvas(width, height);
  const blur = createBlur(scene, makeCanvas);
  drawScene(base.getContext("2d"), scene, images, { blur });
  const layers = buildLightLayers(scene, base, images, makeCanvas, blur);
  const nightBase = makeCanvas(width, height);
  drawNight(nightBase.getContext("2d"), scene, base, layers, images, makeCanvas, blur);
  const lampLayer = buildLampLayer(scene, layers, images, makeCanvas);

  const canvas = document.getElementById("scene");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d");
  const now = () => performance.now();
  const options = parseOptions(location.search);
  const states = createLights(scene, options, now());

  let pending = false;
  const frame = () => {
    pending = false;
    const t = now();
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.drawImage(nightBase, 0, 0);
    drawLights(ctx, scene, layers, scene.lights.map((l) => brightness(states.get(l.name), t, scene.fade_ms)), images, lampLayer);
    if ([...states.values()].some((s) => fading(s, t, scene.fade_ms))) {
      schedule();
    }
  };
  const schedule = () => {
    if (!pending) {
      pending = true;
      requestAnimationFrame(frame);
    }
  };
  const pixelOf = (ev) => canvasPixel(canvas.getBoundingClientRect(), width, height, ev.clientX, ev.clientY);
  canvas.addEventListener("click", (ev) => {
    if (clickLight(scene, states, pixelOf(ev), now()) !== null) {
      schedule();
    }
  });
  canvas.addEventListener("mousemove", (ev) => {
    canvas.style.cursor = lightAt(scene, pixelOf(ev)) === null ? "" : "pointer";
  });
  if (options.toggleEvery !== null) {
    startToggling(scene, states, options.toggleEvery, now, schedule);
  }
  frame();
}

start().catch((err) => {
  document.getElementById("error").textContent = String(err);
});
