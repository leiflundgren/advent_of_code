package task6

import (
	"slices"
	"testing"
)

// names is what a list of nodes is checked against, since the names are what
// a failing test needs to show.
func names(nodes []*Node) []string {
	out := make([]string, len(nodes))
	for i, n := range nodes {
		out[i] = n.Name()
	}
	return out
}

// The whole point of the type: one call connects both ends.
func TestConnectIsTwoWay(t *testing.T) {
	a, b := NewNode("a"), NewNode("b")

	if !a.Connect(b) {
		t.Fatal("Connect says nothing was connected")
	}
	if !a.ConnectedTo(b) {
		t.Error("a is not connected to b")
	}
	if !b.ConnectedTo(a) {
		t.Error("b is not connected to a, so the connection is one-way")
	}
}

// A connection that is already there is not made twice, and does not show up
// twice in either node's neighbours.
func TestConnectTwiceChangesNothing(t *testing.T) {
	a, b := NewNode("a"), NewNode("b")
	a.Connect(b)

	if a.Connect(b) {
		t.Error("the second Connect claims it made a new connection")
	}
	if b.Connect(a) {
		t.Error("connecting from the other end claims it made a new connection")
	}
	if a.Degree() != 1 || b.Degree() != 1 {
		t.Errorf("degrees are %d and %d, want 1 and 1", a.Degree(), b.Degree())
	}
}

// Nothing to connect to is not a reason to panic.
func TestConnectRefusesItselfAndNil(t *testing.T) {
	a := NewNode("a")

	if a.Connect(a) {
		t.Error("a node connected to itself")
	}
	if a.Connect(nil) {
		t.Error("a node connected to nil")
	}
	if a.Degree() != 0 {
		t.Errorf("Degree = %d, want 0", a.Degree())
	}
}

func TestConnectAll(t *testing.T) {
	hub := NewNode("hub")
	a, b, c := NewNode("a"), NewNode("b"), NewNode("c")

	if made := hub.ConnectAll(a, b, c, a, nil, hub); made != 3 {
		t.Errorf("ConnectAll made %d connections, want 3", made)
	}
	if got, want := names(hub.Neighbours()), []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Errorf("neighbours = %v, want %v", got, want)
	}
	if !c.ConnectedTo(hub) {
		t.Error("c was not connected back to the hub")
	}
}

// Breaking a connection breaks it at both ends too.
func TestDisconnectIsTwoWay(t *testing.T) {
	a, b, c := NewNode("a"), NewNode("b"), NewNode("c")
	a.ConnectAll(b, c)

	if !a.Disconnect(b) {
		t.Fatal("Disconnect says there was nothing to break")
	}
	if a.ConnectedTo(b) || b.ConnectedTo(a) {
		t.Error("the connection survived at one end")
	}
	// Only that one connection went.
	if got, want := names(a.Neighbours()), []string{"c"}; !slices.Equal(got, want) {
		t.Errorf("a's neighbours = %v, want %v", got, want)
	}

	if a.Disconnect(b) {
		t.Error("disconnecting twice claims it broke something")
	}
	if a.Disconnect(nil) {
		t.Error("disconnecting nil claims it broke something")
	}
}

func TestIsolate(t *testing.T) {
	hub := NewNode("hub")
	a, b := NewNode("a"), NewNode("b")
	hub.ConnectAll(a, b)
	a.Connect(b) // a and b stay joined to each other

	if broken := hub.Isolate(); broken != 2 {
		t.Errorf("Isolate broke %d connections, want 2", broken)
	}
	if hub.Degree() != 0 {
		t.Errorf("the isolated node still has %d connections", hub.Degree())
	}
	if a.ConnectedTo(hub) || b.ConnectedTo(hub) {
		t.Error("the other ends still point at the isolated node")
	}
	if !a.ConnectedTo(b) {
		t.Error("Isolate broke a connection it was not part of")
	}
}

// Neighbours is a copy, in the order the connections were made.
func TestNeighboursIsACopy(t *testing.T) {
	a := NewNode("a")
	b, c := NewNode("b"), NewNode("c")
	a.ConnectAll(c, b)

	got := a.Neighbours()
	if want := []string{"c", "b"}; !slices.Equal(names(got), want) {
		t.Errorf("neighbours = %v, want %v", names(got), want)
	}

	got[0] = NewNode("z")
	if a.Neighbours()[0].Name() != "c" {
		t.Error("changing the returned slice changed the graph")
	}
}

// A small graph used by the walking tests:
//
//	a - b - d
//	|       |
//	c -------
//
//	e (on its own)
func chainGraph() (a, b, c, d, e *Node) {
	a, b, c, d, e = NewNode("a"), NewNode("b"), NewNode("c"), NewNode("d"), NewNode("e")
	a.ConnectAll(b, c)
	b.Connect(d)
	c.Connect(d)
	return a, b, c, d, e
}

func TestWalkVisitsNearestFirstAndOnlyOnce(t *testing.T) {
	a, _, _, _, _ := chainGraph()

	var visited []string
	var depths []int
	a.Walk(func(n *Node, depth int) bool {
		visited = append(visited, n.Name())
		depths = append(depths, depth)
		return true
	})

	if want := []string{"a", "b", "c", "d"}; !slices.Equal(visited, want) {
		t.Errorf("walk visited %v, want %v", visited, want)
	}
	// d is reachable two ways but is visited once, at distance 2.
	if want := []int{0, 1, 1, 2}; !slices.Equal(depths, want) {
		t.Errorf("depths = %v, want %v", depths, want)
	}
}

func TestWalkStopsWhenVisitSaysSo(t *testing.T) {
	a, _, _, _, _ := chainGraph()

	var visited []string
	a.Walk(func(n *Node, _ int) bool {
		visited = append(visited, n.Name())
		return n.Name() != "b"
	})

	if want := []string{"a", "b"}; !slices.Equal(visited, want) {
		t.Errorf("walk visited %v, want %v", visited, want)
	}
}

func TestReachable(t *testing.T) {
	a, _, _, _, e := chainGraph()

	if got, want := names(a.Reachable()), []string{"a", "b", "c", "d"}; !slices.Equal(got, want) {
		t.Errorf("a reaches %v, want %v", got, want)
	}
	// A node on its own reaches itself and nothing else.
	if got, want := names(e.Reachable()), []string{"e"}; !slices.Equal(got, want) {
		t.Errorf("e reaches %v, want %v", got, want)
	}
}

func TestDistance(t *testing.T) {
	a, b, _, d, e := chainGraph()

	cases := []struct {
		from, to *Node
		want     int
	}{
		{a, a, 0},
		{a, b, 1},
		{a, d, 2}, // both ways round are the same length
		{d, a, 2}, // and it reads the same from the far end
		{a, e, -1},
		{e, a, -1},
	}
	for _, c := range cases {
		if got := c.from.Distance(c.to); got != c.want {
			t.Errorf("Distance(%s, %s) = %d, want %d", c.from, c.to, got, c.want)
		}
	}
}

// Connections are what matters, not names: two nodes may share a name without
// being the same node.
func TestNamesNeedNotBeUnique(t *testing.T) {
	a1, a2 := NewNode("a"), NewNode("a")
	b := NewNode("b")
	b.Connect(a1)

	if !b.ConnectedTo(a1) {
		t.Error("b is not connected to the node it was connected to")
	}
	if b.ConnectedTo(a2) {
		t.Error("b counts a same-named node as connected")
	}
}

func TestString(t *testing.T) {
	if got := NewNode("abc").String(); got != "abc" {
		t.Errorf("String = %q, want \"abc\"", got)
	}
}
