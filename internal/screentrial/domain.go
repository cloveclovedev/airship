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
	InnerWallHeight float64 `json:"inner_wall_height"`
	// BaseFloors lie under the rooms. They fill the outline of the home
	// and the balcony, so that the strips between the rooms and the walls
	// have a floor.
	BaseFloors []Room    `json:"base_floors"`
	Rooms      []Room    `json:"rooms"`
	Walls      []Wall    `json:"walls"`
	Doors      []Opening `json:"doors"`
	Windows    []Opening `json:"windows"`
	Furniture  []Item    `json:"furniture"`
	Dog        Item      `json:"dog"`
	Railings   []Railing `json:"railings"`
	Lights     []Light   `json:"lights"`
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
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	W           float64 `json:"w"`
	D           float64 `json:"d"`
	CX          float64 `json:"cx"`
	CY          float64 `json:"cy"`
	R           float64 `json:"r"`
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

// Load reads a scene from r. It fails on an unknown key, on data after the
// scene, and on a scene that breaks a rule of check.
func Load(r io.Reader) (Scene, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var s Scene
	if err := dec.Decode(&s); err != nil {
		return Scene{}, fmt.Errorf("read the scene: %w", err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return Scene{}, errors.New("read the scene: the file has data after the scene")
	}
	if err := check(s); err != nil {
		return Scene{}, err
	}
	return s, nil
}

// check returns an error when the units are not cm, the projection is not
// orthogonal, a size or a height is not positive, a name is empty or not
// unique, a wall kind or an item shape is unknown, or a light names no room.
func check(s Scene) error {
	if s.Units != "cm" {
		return fmt.Errorf("the scene has the units %q, want \"cm\"", s.Units)
	}
	if s.Camera.Projection != "orthogonal" {
		return fmt.Errorf("the camera has the projection %q, want \"orthogonal\"", s.Camera.Projection)
	}
	if s.Screen.Width <= 0 || s.Screen.Height <= 0 {
		return errors.New("the screen size must be positive")
	}
	if s.Camera.Scale <= 0 {
		return errors.New("the camera scale must be positive")
	}
	if s.WallHeight <= 0 || s.InnerWallHeight <= 0 {
		return errors.New("the wall heights must be positive")
	}
	seen := map[string]bool{}
	name := func(n string) error {
		if n == "" {
			return errors.New("the scene has a thing with no name")
		}
		if seen[n] {
			return fmt.Errorf("the scene has the name %q more than once", n)
		}
		seen[n] = true
		return nil
	}
	rooms := map[string]bool{}
	for _, r := range append(append([]Room{}, s.BaseFloors...), s.Rooms...) {
		if err := name(r.Name); err != nil {
			return err
		}
	}
	for _, r := range s.Rooms {
		rooms[r.Name] = true
	}
	for _, w := range s.Walls {
		if err := name(w.Name); err != nil {
			return err
		}
		if w.Kind != "outer" && w.Kind != "inner" {
			return fmt.Errorf("the wall %q has the kind %q, want \"outer\" or \"inner\"", w.Name, w.Kind)
		}
		if w.Height <= 0 {
			return fmt.Errorf("the wall %q has a height that is not positive", w.Name)
		}
	}
	for _, o := range append(append([]Opening{}, s.Doors...), s.Windows...) {
		if err := name(o.Name); err != nil {
			return err
		}
	}
	for _, i := range append(append([]Item{}, s.Furniture...), s.Dog) {
		if err := name(i.Name); err != nil {
			return err
		}
		if i.Shape != "box" && i.Shape != "cylinder" {
			return fmt.Errorf("the item %q has the shape %q, want \"box\" or \"cylinder\"", i.Name, i.Shape)
		}
		if i.H <= 0 {
			return fmt.Errorf("the item %q has a height that is not positive", i.Name)
		}
	}
	for _, r := range s.Railings {
		if err := name(r.Name); err != nil {
			return err
		}
		if r.Height <= 0 {
			return fmt.Errorf("the railing %q has a height that is not positive", r.Name)
		}
	}
	for _, l := range s.Lights {
		if err := name(l.Name); err != nil {
			return err
		}
		if !rooms[l.Room] {
			return fmt.Errorf("the light %q names the room %q, which the scene does not have", l.Name, l.Room)
		}
	}
	return nil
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
