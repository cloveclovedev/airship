// Package screentrial holds the shared scene of the room trial: the layout
// of the home that both screen candidates draw, and the projection from the
// layout in cm to the pixels of the screen. No screen reads it yet.
package screentrial

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
)

// Scene is the layout of the home. Every length is in cm. The x axis points
// to the right and the y axis points down, as in floor-plan.svg, so that y
// grows from the entrance to the balcony. The z axis points up from the
// floor.
type Scene struct {
	// Units names the unit of every length. It is always "cm".
	Units  string `json:"units"`
	Screen Screen `json:"screen"`
	Camera Camera `json:"camera"`
	// FadeMS is the length of the fade between the two states of a light,
	// in milliseconds.
	FadeMS int `json:"fade_ms"`
	// WallHeight is the full height of the walls and of the ceiling.
	WallHeight float64 `json:"wall_height"`
	// InnerWallHeight is the one cut height of every inner wall, so that
	// each room shows.
	InnerWallHeight float64   `json:"inner_wall_height"`
	Rooms           []Room    `json:"rooms"`
	Walls           []Wall    `json:"walls"`
	Doors           []Opening `json:"doors"`
	Windows         []Opening `json:"windows"`
	Furniture       []Item    `json:"furniture"`
	Dog             Item      `json:"dog"`
	Railings        []Railing `json:"railings"`
	Lights          []Light   `json:"lights"`
}

// Screen is the size of the screen in pixels.
type Screen struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Camera is an orthogonal camera that looks from the lower right corner of
// the floor plan toward the upper left.
type Camera struct {
	// Projection is always "orthogonal".
	Projection string `json:"projection"`
	// AzimuthDeg is the angle of the camera from the +y axis toward the +x
	// axis, seen from above. Zero looks from the balcony straight at the
	// entrance.
	AzimuthDeg float64 `json:"azimuth_deg"`
	// ElevationDeg is the angle of the view above the floor. Ninety looks
	// straight down.
	ElevationDeg float64 `json:"elevation_deg"`
	// Scale is the number of pixels for 1 cm.
	Scale float64 `json:"scale"`
	// Origin is the pixel of the point (0, 0, 0).
	Origin Pixel `json:"origin"`
	// Focus is the point in focus for the depth of field.
	Focus Point `json:"focus"`
}

// Point is a place in the scene, in cm.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// Pixel is a place on the screen. X grows to the right and Y grows down
// from the top left corner.
type Pixel struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Room is the floor of one room, as a polygon on the floor.
type Room struct {
	Name    string       `json:"name"`
	Polygon [][2]float64 `json:"polygon"`
	Texture string       `json:"texture"`
}

// Wall is a wall from the floor to Height, along the line from (X1, Y1) to
// (X2, Y2). Kind is "outer" or "inner".
type Wall struct {
	Name    string  `json:"name"`
	Kind    string  `json:"kind"`
	X1      float64 `json:"x1"`
	Y1      float64 `json:"y1"`
	X2      float64 `json:"x2"`
	Y2      float64 `json:"y2"`
	Height  float64 `json:"height"`
	Texture string  `json:"texture"`
}

// Opening is a door or a window along the line from (X1, Y1) to (X2, Y2),
// from the height Bottom to the height Top.
type Opening struct {
	Name    string  `json:"name"`
	X1      float64 `json:"x1"`
	Y1      float64 `json:"y1"`
	X2      float64 `json:"x2"`
	Y2      float64 `json:"y2"`
	Bottom  float64 `json:"bottom"`
	Top     float64 `json:"top"`
	Texture string  `json:"texture"`
}

// Item is a piece of furniture or the dog, standing on the floor with the
// height H. A "box" covers the rectangle from (X, Y) with the width W along
// x and the depth D along y. A "cylinder" covers the circle at (CX, CY) with
// the radius R.
type Item struct {
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	Shape       string  `json:"shape"`
	X           float64 `json:"x,omitempty"`
	Y           float64 `json:"y,omitempty"`
	W           float64 `json:"w,omitempty"`
	D           float64 `json:"d,omitempty"`
	CX          float64 `json:"cx,omitempty"`
	CY          float64 `json:"cy,omitempty"`
	R           float64 `json:"r,omitempty"`
	H           float64 `json:"h"`
	Texture     string  `json:"texture"`
}

// Railing is a railing from the floor to Height, along the line from
// (X1, Y1) to (X2, Y2).
type Railing struct {
	Name    string  `json:"name"`
	X1      float64 `json:"x1"`
	Y1      float64 `json:"y1"`
	X2      float64 `json:"x2"`
	Y2      float64 `json:"y2"`
	Height  float64 `json:"height"`
	Texture string  `json:"texture"`
}

// Light is a light item: a round light with the radius R on the ceiling of
// the room Room, at (X, Y, Z).
type Light struct {
	Name    string  `json:"name"`
	Room    string  `json:"room"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Z       float64 `json:"z"`
	R       float64 `json:"r"`
	Texture string  `json:"texture"`
}

// Load reads a scene from r. It fails on an unknown key, on a unit other
// than cm, on a projection other than orthogonal, and on a screen size or a
// scale that is not positive.
func Load(r io.Reader) (Scene, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var s Scene
	if err := dec.Decode(&s); err != nil {
		return Scene{}, fmt.Errorf("read the scene: %w", err)
	}
	if s.Units != "cm" {
		return Scene{}, fmt.Errorf("the scene has the units %q, want \"cm\"", s.Units)
	}
	if s.Camera.Projection != "orthogonal" {
		return Scene{}, fmt.Errorf("the camera has the projection %q, want \"orthogonal\"", s.Camera.Projection)
	}
	if s.Screen.Width <= 0 || s.Screen.Height <= 0 {
		return Scene{}, errors.New("the screen size must be positive")
	}
	if s.Camera.Scale <= 0 {
		return Scene{}, errors.New("the camera scale must be positive")
	}
	return s, nil
}

// Project returns the pixel of the point p. With the azimuth a and the
// elevation e:
//
//	u = x cos(a) - y sin(a)
//	w = x sin(a) + y cos(a)
//	v = w sin(e) - z cos(e)
//	pixel = (origin.x + scale u, origin.y + scale v)
//
// u is the distance to the right on the screen, and w is the distance toward
// the camera on the floor.
func (c Camera) Project(p Point) Pixel {
	a := c.AzimuthDeg * math.Pi / 180
	e := c.ElevationDeg * math.Pi / 180
	u := p.X*math.Cos(a) - p.Y*math.Sin(a)
	w := p.X*math.Sin(a) + p.Y*math.Cos(a)
	v := w*math.Sin(e) - p.Z*math.Cos(e)
	return Pixel{X: c.Origin.X + c.Scale*u, Y: c.Origin.Y + c.Scale*v}
}
