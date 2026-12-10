// The start of the room scene page of candidate A. The page reads the shared
// scene and its textures from ../art/, then paints the scene once.

import { drawScene, textureNames } from "./draw.js";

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
  const canvas = document.getElementById("scene");
  canvas.width = scene.screen.width;
  canvas.height = scene.screen.height;
  drawScene(canvas.getContext("2d"), scene, images);
}

start().catch((err) => {
  document.getElementById("error").textContent = String(err);
});
