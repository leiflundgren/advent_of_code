package task6

import (
	"slices"
	"strconv"

	"aoc2026/internal/grid"
)

// Node is one point in a graph, known by its id and by the nodes it is
// connected to.
//
// Connections are always two-way: connecting a to b connects b to a, and
// breaking one end breaks the other. A node is never connected to itself, and
// connecting the same pair twice changes nothing.
//
// The zero Node is not usable; make one with NewNode.
type Node struct {
	id int

	// Where the node sits once it has been placed on a grid, and nil until
	// then. A pointer rather than a value because Point{0,0} is itself a
	// real position and so cannot stand for "nowhere".
	pos   *grid.Point
	links []*Node // in the order they were made, so walks are repeatable
}

// NewNode returns a node with the given id, connected to nothing.
func NewNode(id int) *Node {
	return &Node{id: id}
}

// Place records where the node sits on the grid. It keeps a copy, so a later
// change to p does not move the node.
func (n *Node) Place(p grid.Point) { n.pos = &p }

// Pos is where the node was placed, and false if it has not been placed yet.
// The point is returned by value: writing to it does not move the node.
func (n *Node) Pos() (grid.Point, bool) {
	if n.pos == nil {
		return grid.Point{}, false
	}
	return *n.pos, true
}

// Placed reports whether the node has a position.
func (n *Node) Placed() bool { return n.pos != nil }

// Unplace forgets the node's position, as if it had never been placed.
func (n *Node) Unplace() { n.pos = nil }

// ID is what the node is called. Ids are not required to be unique: it is the
// node itself, not its id, that connections are made to.
func (n *Node) ID() int { return n.id }

// Connect joins n and other so that each is a neighbour of the other.
//
// It reports whether this made a new connection. Connecting a node to itself,
// to nil, or to a node it already reaches directly does nothing and returns
// false.
func (n *Node) Connect(other *Node) bool {
	if other == nil || other == n {
		return false
	}
	res := false
	if !n.ConnectedTo(other) {
		n.links = append(n.links, other)
		res = true
	}
	if !other.ConnectedTo(n) {
		other.links = append(other.links, n)
		res = true
	}
	return res
}

// ConnectAll connects n to each of others, skipping the ones it cannot. It
// returns the number of new connections made.
func (n *Node) ConnectAll(others ...*Node) int {
	made := 0
	for _, o := range others {
		if n.Connect(o) {
			made++
		}
	}
	return made
}

// Disconnect breaks the connection between n and other, at both ends.
//
// It reports whether there was one to break.
func (n *Node) Disconnect(other *Node) bool {
	if other == nil || !n.ConnectedTo(other) {
		return false
	}
	n.links = remove(n.links, other)
	other.links = remove(other.links, n)
	return true
}

// Isolate breaks every connection n has, leaving the rest of the graph intact.
// It returns how many connections it broke.
func (n *Node) Isolate() int {
	broken := len(n.links)
	for _, o := range slices.Clone(n.links) {
		n.Disconnect(o)
	}
	return broken
}

// ConnectedTo reports whether other is a direct neighbour of n.
func (n *Node) ConnectedTo(other *Node) bool {
	return slices.Contains(n.links, other)
}

// Neighbours returns the nodes n is directly connected to, oldest connection
// first, as a copy: changing it does not change the graph.
func (n *Node) Neighbours() []*Node { return slices.Clone(n.links) }

// Degree is how many nodes n is directly connected to.
func (n *Node) Degree() int { return len(n.links) }

// Walk visits n and everything reachable from it, breadth first, nearest
// first, visiting each node exactly once however many ways there are to it.
//
// visit is given the node and its distance from n in connections, n itself
// being at 0. Returning false from visit stops the walk there and then.
func (n *Node) Walk(visit func(node *Node, depth int) bool) {
	seen := map[*Node]bool{n: true}
	queue := []*Node{n}

	for depth := 0; len(queue) > 0; depth++ {
		var next []*Node
		for _, node := range queue {
			if !visit(node, depth) {
				return
			}
			for _, o := range node.links {
				if !seen[o] {
					seen[o] = true
					next = append(next, o)
				}
			}
		}
		queue = next
	}
}

// Reachable returns every node that can be reached from n, n included,
// nearest first. Nodes the same distance away come in the order their
// connections were made.
func (n *Node) Reachable() []*Node {
	var found []*Node
	n.Walk(func(node *Node, _ int) bool {
		found = append(found, node)
		return true
	})
	return found
}

// Distance is the fewest connections between n and to, 0 for n itself and -1
// when there is no way from one to the other.
func (n *Node) Distance(to *Node) int {
	d := -1
	n.Walk(func(node *Node, depth int) bool {
		if node != to {
			return true
		}
		d = depth
		return false
	})
	return d
}

// String is the node's id, so a node prints readably.
func (n *Node) String() string { return strconv.Itoa(n.id) }

// remove drops the first occurrence of target from nodes, keeping the order
// of the rest.
func remove(nodes []*Node, target *Node) []*Node {
	if i := slices.Index(nodes, target); i >= 0 {
		return slices.Delete(nodes, i, i+1)
	}
	return nodes
}
