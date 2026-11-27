// compile -ccmp_gen -d=ssa/check/on

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Issue 80102: ARM64 conditional branch merging must not leave a CCMP
// in a block that is not dominated by its operands.

package p

func set(*int) {}

type Edge struct {
	V1 int
	V2 int
}

func (e Edge) CanonicalOrder() Edge {
	if e.V1 > e.V2 {
		return Edge{V1: e.V2, V2: e.V1}
	}
	return e
}

func f(edges map[Edge]*int, nodeToEdges map[int]map[Edge]struct{}, nodeID int, e int) {
	eAssociated := len(nodeToEdges[e]) > 0
	for edgeID := range nodeToEdges[nodeID] {
		hostMap := edges[edgeID]
		if hostMap == nil || !eAssociated {
			continue
		}

		var targetNode int
		if edgeID.V2 == nodeID {
			targetNode = edgeID.V1
		} else {
			targetNode = edgeID.V2
		}
		_ = Edge{V1: e, V2: targetNode}.CanonicalOrder()

		set(hostMap)
	}
}
