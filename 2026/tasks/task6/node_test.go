package task6

import (
	"slices"
	"testing"
)

// ids is what a list of nodes is checked against, since the ids are what a
// failing test needs to show.
func ids(nodes []*Node) []int {
	out := make([]int, len(nodes))
	for i, n := range nodes {
		out[i] = n.ID()
	}
	return out
}

// The whole point of the type: one call connects both ends.
func TestConnectIsTwoWay(t *testing.T) {
	a, b := NewNode(1), NewNode(2)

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
	a, b := NewNode(1), NewNode(2)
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
	a := NewNode(1)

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
	hub := NewNode(0)
	a, b, c := NewNode(1), NewNode(2), NewNode(3)

	if made := hub.ConnectAll(a, b, c, a, nil, hub); made != 3 {
		t.Errorf("ConnectAll made %d connections, want 3", made)
	}
	if got, want := ids(hub.Neighbours()), []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("neighbours = %v, want %v", got, want)
	}
	if !c.ConnectedTo(hub) {
		t.Error("c was not connected back to the hub")
	}
}

// Breaking a connection breaks it at both ends too.
func TestDisconnectIsTwoWay(t *testing.T) {
	a, b, c := NewNode(1), NewNode(2), NewNode(3)
	a.ConnectAll(b, c)

	if !a.Disconnect(b) {
		t.Fatal("Disconnect says there was nothing to break")
	}
	if a.ConnectedTo(b) || b.ConnectedTo(a) {
		t.Error("the connection survived at one end")
	}
	// Only that one connection went.
	if got, want := ids(a.Neighbours()), []int{3}; !slices.Equal(got, want) {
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
	hub := NewNode(0)
	a, b := NewNode(1), NewNode(2)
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
	a := NewNode(1)
	b, c := NewNode(2), NewNode(3)
	a.ConnectAll(c, b)

	got := a.Neighbours()
	if want := []int{3, 2}; !slices.Equal(ids(got), want) {
		t.Errorf("neighbours = %v, want %v", ids(got), want)
	}

	got[0] = NewNode(99)
	if a.Neighbours()[0].ID() != 3 {
		t.Error("changing the returned slice changed the graph")
	}
}

// A small graph used by the walking tests:
//
//	1 - 2 - 4
//	|       |
//	3 -------
//
//	5 (on its own)
func chainGraph() (a, b, c, d, e *Node) {
	a, b, c, d, e = NewNode(1), NewNode(2), NewNode(3), NewNode(4), NewNode(5)
	a.ConnectAll(b, c)
	b.Connect(d)
	c.Connect(d)
	return a, b, c, d, e
}

func TestWalkVisitsNearestFirstAndOnlyOnce(t *testing.T) {
	a, _, _, _, _ := chainGraph()

	var visited []int
	var depths []int
	a.Walk(func(n *Node, depth int) bool {
		visited = append(visited, n.ID())
		depths = append(depths, depth)
		return true
	})

	if want := []int{1, 2, 3, 4}; !slices.Equal(visited, want) {
		t.Errorf("walk visited %v, want %v", visited, want)
	}
	// d is reachable two ways but is visited once, at distance 2.
	if want := []int{0, 1, 1, 2}; !slices.Equal(depths, want) {
		t.Errorf("depths = %v, want %v", depths, want)
	}
}

func TestWalkStopsWhenVisitSaysSo(t *testing.T) {
	a, _, _, _, _ := chainGraph()

	var visited []int
	a.Walk(func(n *Node, _ int) bool {
		visited = append(visited, n.ID())
		return n.ID() != 2
	})

	if want := []int{1, 2}; !slices.Equal(visited, want) {
		t.Errorf("walk visited %v, want %v", visited, want)
	}
}

func TestReachable(t *testing.T) {
	a, _, _, _, e := chainGraph()

	if got, want := ids(a.Reachable()), []int{1, 2, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("a reaches %v, want %v", got, want)
	}
	// A node on its own reaches itself and nothing else.
	if got, want := ids(e.Reachable()), []int{5}; !slices.Equal(got, want) {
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

// Connections are what matters, not ids: two nodes may share an id without
// being the same node.
func TestIDsNeedNotBeUnique(t *testing.T) {
	a1, a2 := NewNode(1), NewNode(1)
	b := NewNode(2)
	b.Connect(a1)

	if !b.ConnectedTo(a1) {
		t.Error("b is not connected to the node it was connected to")
	}
	if b.ConnectedTo(a2) {
		t.Error("b counts a node with the same id as connected")
	}
}

func TestString(t *testing.T) {
	if got := NewNode(123).String(); got != "123" {
		t.Errorf("String = %q, want \"123\"", got)
	}
}
