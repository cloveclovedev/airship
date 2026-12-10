package screentrial

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

const (
	scenePath     = "../../screen-trial/art/scene.json"
	casesPath     = "../../screen-trial/art/projection-cases.json"
	floorPlanPath = "../../docs/ja/designs/screen-trial/floor-plan.svg"
)

func loadScene(t *testing.T) Scene {
	t.Helper()
	f, err := os.Open(scenePath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	s, err := Load(f)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// names returns every name of the scene, with the number of times that it
// appears.
func names(s Scene) map[string]int {
	n := map[string]int{}
	for _, r := range append(append([]Room{}, s.BaseFloors...), s.Rooms...) {
		n[r.Name]++
	}
	for _, w := range s.Walls {
		n[w.Name]++
	}
	for _, o := range append(append([]Opening{}, s.Doors...), s.Windows...) {
		n[o.Name]++
	}
	for _, i := range s.Furniture {
		n[i.Name]++
	}
	n[s.Dog.Name]++
	for _, r := range s.Railings {
		n[r.Name]++
	}
	for _, l := range s.Lights {
		n[l.Name]++
	}
	for _, l := range s.FixedLights {
		n[l.Name]++
	}
	return n
}

func TestSceneNamesEachThingOnce(t *testing.T) {
	s := loadScene(t)
	want := []string{
		"entrance", "hall", "toilet", "powder_room", "bathroom", "main_room", "balcony",
		"shoe_cabinet", "storage", "kitchen", "refrigerator", "washing_machine", "washbasin",
		"closet", "dog_house", "dog_toilet", "dog_water", "sofa", "coffee_table", "desk",
		"chair", "rack", "bed", "pillar",
		"dog", "balcony_railing", "toilet_light", "powder_room_light",
		"entrance_light", "hall_light_1", "kitchen_light", "hall_light_2", "washbasin_light",
		"bathroom_light", "main_room_light_1", "main_room_light_2", "display_bar",
	}
	got := names(s)
	for _, name := range want {
		if got[name] != 1 {
			t.Errorf("the scene has %q %d times, want 1", name, got[name])
		}
	}
	for name, count := range got {
		if count != 1 {
			t.Errorf("the scene has %q %d times, want 1", name, count)
		}
	}
	if len(s.Doors) != 5 {
		t.Errorf("the scene has %d doors, want 5", len(s.Doors))
	}
	if len(s.Windows) != 2 {
		t.Errorf("the scene has %d windows, want 2", len(s.Windows))
	}
	rooms := map[string]bool{}
	for _, r := range s.Rooms {
		rooms[r.Name] = true
	}
	for _, l := range s.Lights {
		if !rooms[l.Room] {
			t.Errorf("the light %q names the room %q, which the scene does not have", l.Name, l.Room)
		}
	}
	for _, l := range s.FixedLights {
		if !rooms[l.Room] {
			t.Errorf("the fixed light %q names the room %q, which the scene does not have", l.Name, l.Room)
		}
	}
}

// svgShape is one rect, circle, line, polygon, or text of floor-plan.svg, in the order of
// the file.
type svgShape struct {
	kind  string
	attrs map[string]string
	text  string
}

func readFloorPlan(t *testing.T) []svgShape {
	t.Helper()
	f, err := os.Open(floorPlanPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := xml.NewDecoder(f)
	var shapes []svgShape
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return shapes
		}
		if err != nil {
			t.Fatal(err)
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		sh := svgShape{kind: start.Name.Local, attrs: map[string]string{}}
		for _, a := range start.Attr {
			sh.attrs[a.Name.Local] = a.Value
		}
		switch sh.kind {
		case "rect", "circle", "line", "polygon":
		case "text":
			var body string
			if err := dec.DecodeElement(&body, &start); err != nil {
				t.Fatal(err)
			}
			sh.text = body
		default:
			continue
		}
		shapes = append(shapes, sh)
	}
}

func attr(t *testing.T, sh svgShape, name string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(sh.attrs[name], 64)
	if err != nil {
		t.Fatalf("the %s of the floor plan has the %s %q", sh.kind, name, sh.attrs[name])
	}
	return v
}

// rects returns the rectangle (x, y, width, depth) of each room with a
// rectangular floor and of each box, by name.
func rects(s Scene) map[string][4]float64 {
	r := map[string][4]float64{}
	for _, room := range s.Rooms {
		if len(room.Polygon) != 4 {
			continue
		}
		minX, minY := math.Inf(1), math.Inf(1)
		maxX, maxY := math.Inf(-1), math.Inf(-1)
		for _, p := range room.Polygon {
			minX, maxX = math.Min(minX, p[0]), math.Max(maxX, p[0])
			minY, maxY = math.Min(minY, p[1]), math.Max(maxY, p[1])
		}
		r[room.Name] = [4]float64{minX, minY, maxX - minX, maxY - minY}
	}
	for _, i := range s.Furniture {
		if i.Shape == "box" {
			r[i.Name] = [4]float64{i.X, i.Y, i.W, i.D}
		}
	}
	return r
}

func near(a, b float64) bool { return math.Abs(a-b) <= 1 }

func TestSceneFollowsFloorPlan(t *testing.T) {
	s := loadScene(t)
	shapes := readFloorPlan(t)
	// The first word of each label of the floor plan, and the name in the
	// scene.
	labels := map[string]string{
		"玄関": "entrance", "下駄箱": "shoe_cabinet", "物入": "storage", "トイレ": "toilet",
		"キッチン": "kitchen", "洗濯機": "washing_machine", "洗面台": "washbasin",
		"冷蔵庫": "refrigerator", "クロゼット": "closet", "浴室": "bathroom",
		"犬小屋": "dog_house", "ソファ": "sofa", "コーヒー": "coffee_table",
		"犬のトイレ": "dog_toilet", "犬の水": "dog_water", "デスク": "desk",
		"ラック": "rack", "ベッド": "bed", "バルコニー": "balcony",
	}
	boxes := rects(s)
	found := map[string]bool{}
	check := func(name string, sh svgShape) {
		got, ok := boxes[name]
		if !ok {
			t.Errorf("the scene has no rectangle %q", name)
			return
		}
		want := [4]float64{attr(t, sh, "x"), attr(t, sh, "y"), attr(t, sh, "width"), attr(t, sh, "height")}
		for k := range want {
			if !near(got[k], want[k]) {
				t.Errorf("%q is at %v, the floor plan has %v", name, got, want)
				break
			}
		}
		found[name] = true
	}
	var lights []svgShape
	for k, sh := range shapes {
		switch {
		case sh.kind == "rect" && sh.attrs["fill"] == "#999":
			check("pillar", sh)
		case sh.kind == "rect" && sh.attrs["stroke"] == "#555" && k+1 < len(shapes) && shapes[k+1].kind == "text":
			label := strings.TrimSpace(shapes[k+1].text)
			name, ok := labels[label]
			if !ok {
				t.Errorf("the floor plan has the label %q, which the test does not know", label)
				continue
			}
			check(name, sh)
		case sh.kind == "circle" && sh.attrs["fill"] == "#ffd400":
			lights = append(lights, sh)
		case sh.kind == "circle" && k+1 < len(shapes) && strings.TrimSpace(shapes[k+1].text) == "椅子":
			found["chair"] = true
			var chair Item
			for _, i := range s.Furniture {
				if i.Name == "chair" {
					chair = i
				}
			}
			if chair.Shape != "cylinder" || !near(chair.CX, attr(t, sh, "cx")) || !near(chair.CY, attr(t, sh, "cy")) || !near(chair.R, attr(t, sh, "r")) {
				t.Errorf("the chair is %+v, the floor plan has %v", chair, sh.attrs)
			}
		}
	}
	for _, name := range labels {
		if !found[name] {
			t.Errorf("the floor plan has no rectangle for %q", name)
		}
	}
	for _, name := range []string{"pillar", "chair"} {
		if !found[name] {
			t.Errorf("the floor plan has no %q", name)
		}
	}
	// The floor plan draws the toilet light first, then the powder room
	// light.
	order := []string{"toilet_light", "powder_room_light"}
	if len(lights) != len(order) || len(s.Lights) != len(order) {
		t.Fatalf("the floor plan has %d lights and the scene has %d, want %d", len(lights), len(s.Lights), len(order))
	}
	for k, sh := range lights {
		l := s.Lights[k]
		if l.Name != order[k] || !near(l.X, attr(t, sh, "cx")) || !near(l.Y, attr(t, sh, "cy")) || !near(l.R, attr(t, sh, "r")) {
			t.Errorf("the light %d is %+v, the floor plan has %s at %v", k, l, order[k], sh.attrs)
		}
	}
}

// fixedLightMarks returns each mark of a fixed light of floor-plan.svg, in
// the order of the file.
func fixedLightMarks(t *testing.T) []svgShape {
	t.Helper()
	var marks []svgShape
	for _, sh := range readFloorPlan(t) {
		if sh.attrs["stroke"] == "#e0601a" {
			marks = append(marks, sh)
		}
	}
	return marks
}

func TestSceneKeepsTheTwoLightItems(t *testing.T) {
	s := loadScene(t)
	want := []string{"toilet_light", "powder_room_light"}
	var got []string
	for _, l := range s.Lights {
		got = append(got, l.Name)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("the light items are %v, want %v", got, want)
	}
}

func TestSceneFixedLightsFollowFloorPlan(t *testing.T) {
	s := loadScene(t)
	marks := fixedLightMarks(t)
	if len(marks) != len(s.FixedLights) {
		t.Fatalf("the floor plan has %d fixed lights and the scene has %d", len(marks), len(s.FixedLights))
	}
	for k, sh := range marks {
		l := s.FixedLights[k]
		switch sh.kind {
		case "circle":
			if l.Kind == "bar" || !near(l.X, attr(t, sh, "cx")) || !near(l.Y, attr(t, sh, "cy")) || !near(l.R, attr(t, sh, "r")) {
				t.Errorf("the fixed light %d is %+v, the floor plan has a circle at %v", k, l, sh.attrs)
			}
		case "rect":
			if l.Kind != "bar" || !near(l.X, attr(t, sh, "x")) || !near(l.Y, attr(t, sh, "y")) || !near(l.W, attr(t, sh, "width")) || !near(l.D, attr(t, sh, "height")) {
				t.Errorf("the fixed light %d is %+v, the floor plan has a rectangle at %v", k, l, sh.attrs)
			}
		default:
			t.Errorf("the floor plan has a fixed light as a %s", sh.kind)
		}
	}
}

func TestSceneFixedLightsKeepTheirUsualState(t *testing.T) {
	s := loadScene(t)
	marks := fixedLightMarks(t)
	if len(marks) != len(s.FixedLights) {
		t.Fatalf("the floor plan has %d fixed lights and the scene has %d", len(marks), len(s.FixedLights))
	}
	off := 0
	for k, sh := range marks {
		l := s.FixedLights[k]
		dashed := sh.attrs["stroke-dasharray"] != ""
		if dashed {
			off++
		}
		if l.On == nil {
			t.Errorf("the fixed light %q has no on", l.Name)
		} else if *l.On == dashed {
			t.Errorf("the fixed light %q has on %v, the floor plan mark is dashed: %v", l.Name, *l.On, dashed)
		}
	}
	if off != 1 {
		t.Errorf("the floor plan has %d dashed marks, want 1", off)
	}
	sinks := 0
	for _, l := range append(append([]Light{}, s.Lights...), lightsOf(s.FixedLights)...) {
		if l.Kind == "sink" {
			sinks++
		}
		if (l.Color == "white") != (l.Kind == "sink") {
			t.Errorf("the light %q of the kind %q has the color %q", l.Name, l.Kind, l.Color)
		}
	}
	if sinks != 2 {
		t.Errorf("the scene has %d sink lights, want 2", sinks)
	}
}

func TestSceneLightsHaveTheirBrightnessAndHeight(t *testing.T) {
	s := loadScene(t)
	for _, l := range append(append([]Light{}, s.Lights...), lightsOf(s.FixedLights)...) {
		if l.Kind == "ceiling" && l.Brightness != 1 {
			t.Errorf("the ceiling light %q has the brightness %v, want 1", l.Name, l.Brightness)
		}
		if l.Kind != "ceiling" && l.Brightness >= 1 {
			t.Errorf("the %s light %q has the brightness %v, want less than 1", l.Kind, l.Name, l.Brightness)
		}
		if l.Z <= 0 || l.Z > s.WallHeight {
			t.Errorf("the light %q has the height %v, want above 0 and at most %v", l.Name, l.Z, s.WallHeight)
		}
	}
}

// lightsOf returns the Light of each fixed light.
func lightsOf(fixed []FixedLight) []Light {
	var l []Light
	for _, f := range fixed {
		l = append(l, f.Light)
	}
	return l
}

func TestSceneLeavesOutTheNearWalls(t *testing.T) {
	s := loadScene(t)
	inner := 0
	for _, w := range s.Walls {
		switch w.Kind {
		case "outer":
			if (w.X1 == 279.8 && w.X2 == 279.8) || (w.Y1 == 842.2 && w.Y2 == 842.2) {
				t.Errorf("the outer wall %q is on the right or the near side", w.Name)
			}
			if w.Height != s.WallHeight {
				t.Errorf("the outer wall %q has the height %v, want %v", w.Name, w.Height, s.WallHeight)
			}
		case "inner":
			inner++
			if w.Height != s.InnerWallHeight {
				t.Errorf("the inner wall %q has the height %v, want %v", w.Name, w.Height, s.InnerWallHeight)
			}
		default:
			t.Errorf("the wall %q has the kind %q", w.Name, w.Kind)
		}
	}
	if inner == 0 {
		t.Error("the scene has no inner wall")
	}
	if s.InnerWallHeight <= 0 || s.InnerWallHeight >= s.WallHeight {
		t.Errorf("the inner wall height is %v, want a value between 0 and %v", s.InnerWallHeight, s.WallHeight)
	}
}

// bounds returns the smallest and the largest x and y of the scene.
func bounds(s Scene) (minX, minY, maxX, maxY float64) {
	minX, minY = math.Inf(1), math.Inf(1)
	maxX, maxY = math.Inf(-1), math.Inf(-1)
	add := func(x, y float64) {
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	for _, r := range append(append([]Room{}, s.BaseFloors...), s.Rooms...) {
		for _, p := range r.Polygon {
			add(p[0], p[1])
		}
	}
	for _, w := range s.Walls {
		add(w.X1, w.Y1)
		add(w.X2, w.Y2)
	}
	for _, r := range s.Railings {
		add(r.X1, r.Y1)
		add(r.X2, r.Y2)
	}
	for _, i := range append(append([]Item{}, s.Furniture...), s.Dog) {
		if i.Shape == "cylinder" {
			add(i.CX-i.R, i.CY-i.R)
			add(i.CX+i.R, i.CY+i.R)
		} else {
			add(i.X, i.Y)
			add(i.X+i.W, i.Y+i.D)
		}
	}
	return minX, minY, maxX, maxY
}

func TestProjectFitsTheSceneOnTheScreen(t *testing.T) {
	s := loadScene(t)
	if s.Screen.Width != 1600 || s.Screen.Height != 2560 {
		t.Errorf("the screen is %dx%d, want 1600x2560", s.Screen.Width, s.Screen.Height)
	}
	minX, minY, maxX, maxY := bounds(s)
	left, top := math.Inf(1), math.Inf(1)
	right, bottom := math.Inf(-1), math.Inf(-1)
	for _, x := range []float64{minX, maxX} {
		for _, y := range []float64{minY, maxY} {
			for _, z := range []float64{0, s.WallHeight} {
				p := s.Camera.Project(Point{X: x, Y: y, Z: z})
				if p.X < 0 || p.X > float64(s.Screen.Width) || p.Y < 0 || p.Y > float64(s.Screen.Height) {
					t.Errorf("the corner (%v, %v, %v) is at the pixel %v, outside the screen", x, y, z, p)
				}
				left, right = math.Min(left, p.X), math.Max(right, p.X)
				top, bottom = math.Min(top, p.Y), math.Max(bottom, p.Y)
			}
		}
	}
	width := (right - left) / float64(s.Screen.Width)
	height := (bottom - top) / float64(s.Screen.Height)
	if width < 0.9 && height < 0.9 {
		t.Errorf("the scene fills %.2f of the width and %.2f of the height, want at least 0.9 of one", width, height)
	}
}

func TestProjectMatchesTheCases(t *testing.T) {
	s := loadScene(t)
	b, err := os.ReadFile(casesPath)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		TolerancePX float64 `json:"tolerance_px"`
		Cases       []struct {
			Point Point `json:"point"`
			Pixel Pixel `json:"pixel"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Cases) < 5 {
		t.Errorf("the file has %d cases, want at least 5", len(file.Cases))
	}
	for _, c := range file.Cases {
		got := s.Camera.Project(c.Point)
		if math.Abs(got.X-c.Pixel.X) > file.TolerancePX || math.Abs(got.Y-c.Pixel.Y) > file.TolerancePX {
			t.Errorf("Project(%+v) = %+v, want %+v", c.Point, got, c.Pixel)
		}
	}
}

// validScene is the smallest scene that Load accepts.
const validScene = `{
  "units": "cm",
  "screen": {"width": 10, "height": 10},
  "camera": {"projection": "orthogonal", "scale": 1},
  "wall_height": 240,
  "inner_wall_height": 60,
  "rooms": [{"name": "hall"}],
  "walls": [{"name": "wall", "kind": "inner", "height": 60}],
  "furniture": [{"name": "desk", "shape": "box", "h": 70}],
  "dog": {"name": "dog", "shape": "box", "h": 28},
  "lights": [{"name": "light", "room": "hall", "kind": "ceiling", "color": "warm_white", "brightness": 1}],
  "fixed_lights": [{"name": "lamp", "room": "hall", "kind": "bar", "color": "white", "brightness": 0.5, "on": true, "w": 50, "d": 5, "z": 120},
    {"name": "spot", "room": "hall", "kind": "sink", "color": "white", "brightness": 0.5, "on": false, "r": 6, "z": 190}]
}`

func TestLoadAcceptsAValidScene(t *testing.T) {
	if _, err := Load(strings.NewReader(validScene)); err != nil {
		t.Fatal(err)
	}
}

func TestLoadRejectsABadScene(t *testing.T) {
	for name, change := range map[string][2]string{
		"unknown key":               {`"units": "cm",`, `"units": "cm", "extra": 1,`},
		"other units":               {`"units": "cm"`, `"units": "m"`},
		"perspective":               {`"orthogonal"`, `"perspective"`},
		"empty screen":              {`"width": 10`, `"width": 0`},
		"zero scale":                {`"scale": 1`, `"scale": 0`},
		"zero wall height":          {`"wall_height": 240`, `"wall_height": 0`},
		"unknown wall kind":         {`"kind": "inner"`, `"kind": "middle"`},
		"zero wall":                 {`"kind": "inner", "height": 60`, `"kind": "inner", "height": 0`},
		"unknown shape":             {`"shape": "box", "h": 70`, `"shape": "cone", "h": 70`},
		"zero item":                 {`"h": 70`, `"h": 0`},
		"light in no room":          {`"room": "hall"`, `"room": "attic"`},
		"unknown light kind":        {`"kind": "ceiling"`, `"kind": "floor"`},
		"unknown fixed light kind":  {`"kind": "bar"`, `"kind": "lamp"`},
		"unknown light color":       {`"color": "warm_white"`, `"color": "red"`},
		"unknown fixed light color": {`"color": "white"`, `"color": "blue"`},
		"zero brightness":           {`"brightness": 1`, `"brightness": 0`},
		"negative brightness":       {`"brightness": 0.5`, `"brightness": -0.5`},
		"fixed light in no room":    {`"name": "lamp", "room": "hall"`, `"name": "lamp", "room": "attic"`},
		"bar light item":            {`"kind": "ceiling"`, `"kind": "bar"`},
		"fixed light with no on":    {`"on": true, `, ``},
		"bar with no width":         {`"w": 50, `, ``},
		"bar with zero depth":       {`"d": 5`, `"d": 0`},
		"bar with an r":             {`"d": 5,`, `"d": 5, "r": 6,`},
		"fixed light with no z":     {`, "z": 120`, ``},
		"fixed light below floor":   {`"z": 190`, `"z": -10`},
		"fixed light above ceiling": {`"z": 120`, `"z": 300`},
		"round light with no r":     {`"r": 6`, `"r": 0`},
		"round light with a box":    {`"on": false, "r": 6`, `"on": false, "r": 6, "w": 10, "d": 10`},
		"duplicate name":            {`"name": "desk"`, `"name": "dog"`},
		"empty name":                {`"name": "desk"`, `"name": ""`},
		"data after":                {"]\n}", "]\n}{\"units\": \"m\"}"},
		"not json":                  {`{`, `units: cm`},
	} {
		t.Run(name, func(t *testing.T) {
			body := strings.Replace(validScene, change[0], change[1], 1)
			if body == validScene {
				t.Fatalf("the change %q does not apply", change[0])
			}
			if _, err := Load(strings.NewReader(body)); err == nil {
				t.Error("Load returned no error")
			}
		})
	}
}

// segment is a line from (x1, y1) to (x2, y2).
type segment [4]float64

func sameSegment(a, b segment) bool {
	return (near(a[0], b[0]) && near(a[1], b[1]) && near(a[2], b[2]) && near(a[3], b[3])) ||
		(near(a[0], b[2]) && near(a[1], b[3]) && near(a[2], b[0]) && near(a[3], b[1]))
}

func svgSegment(t *testing.T, sh svgShape) segment {
	t.Helper()
	return segment{attr(t, sh, "x1"), attr(t, sh, "y1"), attr(t, sh, "x2"), attr(t, sh, "y2")}
}

// matchOnce reports an error unless want matches exactly one segment of
// got.
func matchOnce(t *testing.T, what string, want segment, got []segment) {
	t.Helper()
	n := 0
	for _, g := range got {
		if sameSegment(want, g) {
			n++
		}
	}
	if n != 1 {
		t.Errorf("the %s %v of the floor plan matches %d things of the scene, want 1", what, want, n)
	}
}

func parsePoints(t *testing.T, list string) [][2]float64 {
	t.Helper()
	var pts [][2]float64
	for _, pair := range strings.Fields(list) {
		xy := strings.Split(pair, ",")
		if len(xy) != 2 {
			t.Fatalf("the floor plan has the point %q", pair)
		}
		x, errX := strconv.ParseFloat(xy[0], 64)
		y, errY := strconv.ParseFloat(xy[1], 64)
		if errX != nil || errY != nil {
			t.Fatalf("the floor plan has the point %q", pair)
		}
		pts = append(pts, [2]float64{x, y})
	}
	return pts
}

func samePolygon(a, b [][2]float64) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !near(a[k][0], b[k][0]) || !near(a[k][1], b[k][1]) {
			return false
		}
	}
	return true
}

func TestSceneFollowsFloorPlanLines(t *testing.T) {
	s := loadScene(t)
	var inner, outer, doors, windows []segment
	for _, w := range s.Walls {
		if w.Kind == "inner" {
			inner = append(inner, segment{w.X1, w.Y1, w.X2, w.Y2})
		} else {
			outer = append(outer, segment{w.X1, w.Y1, w.X2, w.Y2})
		}
	}
	for _, d := range s.Doors {
		doors = append(doors, segment{d.X1, d.Y1, d.X2, d.Y2})
	}
	for _, w := range s.Windows {
		windows = append(windows, segment{w.X1, w.Y1, w.X2, w.Y2})
	}
	floors := map[string][][2]float64{}
	for _, f := range s.BaseFloors {
		floors[f.Name] = f.Polygon
	}
	counts := map[string]int{}
	for _, sh := range readFloorPlan(t) {
		switch {
		case sh.kind == "line" && sh.attrs["stroke"] == "#333":
			counts["inner wall"]++
			matchOnce(t, "inner wall", svgSegment(t, sh), inner)
		case sh.kind == "line" && sh.attrs["stroke"] == "#d33":
			counts["door"]++
			matchOnce(t, "door", svgSegment(t, sh), doors)
		case sh.kind == "line" && sh.attrs["stroke"] == "#36c":
			counts["window"]++
			matchOnce(t, "window", svgSegment(t, sh), windows)
		case sh.kind == "polygon":
			counts["outline"]++
			pts := parsePoints(t, sh.attrs["points"])
			if !samePolygon(pts, floors["home_floor"]) {
				t.Errorf("home_floor is %v, the outline of the floor plan is %v", floors["home_floor"], pts)
			}
			// The outline runs clockwise on the screen, so (dy, -dx) points
			// out of the home. The walls that face right or near are
			// left out.
			for k := range pts {
				a, b := pts[k], pts[(k+1)%len(pts)]
				edge := segment{a[0], a[1], b[0], b[1]}
				outX, outY := b[1]-a[1], -(b[0] - a[0])
				if outX > 0 || outY > 0 {
					for _, o := range outer {
						if sameSegment(edge, o) {
							t.Errorf("the scene has the outer wall %v, which faces the camera", o)
						}
					}
					continue
				}
				counts["outer wall"]++
				matchOnce(t, "outer wall", edge, outer)
			}
		case sh.kind == "rect" && sh.attrs["stroke-dasharray"] != "":
			counts["balcony outline"]++
			x, y := attr(t, sh, "x"), attr(t, sh, "y")
			w, h := attr(t, sh, "width"), attr(t, sh, "height")
			want := [][2]float64{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}}
			if !samePolygon(want, floors["balcony_floor"]) {
				t.Errorf("balcony_floor is %v, the balcony outline of the floor plan is %v", floors["balcony_floor"], want)
			}
		}
	}
	want := map[string]int{"inner wall": len(inner), "outer wall": len(outer), "door": len(doors), "window": len(windows), "outline": 1, "balcony outline": 1}
	for what, n := range want {
		if counts[what] != n {
			t.Errorf("the floor plan has %d of %q, the scene has %d", counts[what], what, n)
		}
	}
}
