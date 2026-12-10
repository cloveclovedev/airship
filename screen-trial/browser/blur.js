// The depth of field of the room scene of candidate A. The functions here
// take the camera of ../art/scene.json and return numbers, with no canvas,
// so that the Node tests run them. draw.js blurs each part of the scene by
// the radius that they return.
//
// The focus plane goes through the focus point of the camera, at a right
// angle to the view direction. A point in a band around the plane is sharp.
// Outside the band, the blur radius grows with the distance to the plane, on
// both sides, up to a maximum.

// focusBand is the half width in cm of the band around the focus plane where
// the blur radius is 0.
export const focusBand = 40;
// blurSlope is the growth of the blur radius in pixels for each cm outside
// the band.
export const blurSlope = 0.04;
// maxBlur is the largest blur radius in pixels.
export const maxBlur = 10;
// blurStep is the step in pixels of the radii of blurLevels.
export const blurStep = 0.5;

// toCamera returns the unit vector from the scene toward the camera c of
// scene.json: the view direction, reversed. It is at a right angle to both
// axes of the screen of the projection of ../art/README.md.
export function toCamera(c) {
  const a = (c.azimuth_deg * Math.PI) / 180;
  const e = (c.elevation_deg * Math.PI) / 180;
  return { x: Math.sin(a) * Math.cos(e), y: Math.cos(a) * Math.cos(e), z: Math.sin(e) };
}

// focusDistance returns the signed distance in cm of the point { x, y, z }
// to the focus plane of the camera c: positive in front of the plane, nearer
// to the camera, and negative behind it.
export function focusDistance(c, p) {
  const n = toCamera(c);
  const f = c.focus;
  return (p.x - f.x) * n.x + (p.y - f.y) * n.y + (p.z - f.z) * n.z;
}

// blurRadius returns the blur radius in pixels at the signed distance d in
// cm to the focus plane.
export function blurRadius(d) {
  const outside = Math.abs(d) - focusBand;
  return outside <= 0 ? 0 : Math.min(maxBlur, outside * blurSlope);
}

// blurLevels returns the radii in steps of blurStep, from 0 to maxBlur, each
// with the range { from, to } of the absolute distance in cm where
// blurRadius rounds to that radius. The ranges follow each other from 0 to
// Infinity. draw.js blurs a large plane in strips, one radius for each
// strip.
export function blurLevels() {
  const count = Math.round(maxBlur / blurStep);
  const edge = (k) => focusBand + ((k - 0.5) * blurStep) / blurSlope;
  const levels = [];
  for (let k = 0; k <= count; k++) {
    levels.push({ radius: k * blurStep, from: k === 0 ? 0 : edge(k), to: k === count ? Infinity : edge(k + 1) });
  }
  return levels;
}
