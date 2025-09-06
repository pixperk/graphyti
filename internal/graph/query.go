package graph

type Query struct {
	graph *Graph
}

func NewQuery(g *Graph) *Query {
	return &Query{graph: g}
}

func (q *Query) Match(label string) *NodeMatcher {
	return &NodeMatcher{
		query: q,
		label: label,
		nodes: q.graph.FindNodesByLabel(label),
	}
}

type NodeMatcher struct {
	query *Query
	label string
	nodes []ID
}

func (nm *NodeMatcher) Where(prop, value string) *NodeMatcher {
	if nm.label == "" {
		return nm
	}

	propNodes := nm.query.graph.FindNodesByProperty(nm.label, prop, value)
	filtered := []ID{}

	nodeSet := make(map[ID]struct{})
	for _, id := range nm.nodes {
		nodeSet[id] = struct{}{}
	}

	for _, id := range propNodes {
		if _, exists := nodeSet[id]; exists {
			filtered = append(filtered, id)
		}
	}

	return &NodeMatcher{
		query: nm.query,
		label: nm.label,
		nodes: filtered,
	}
}

func (nm *NodeMatcher) Follow(edgeLabel string) *EdgeTraversal {
	edges := []ID{}
	for _, nodeID := range nm.nodes {
		outEdges := nm.query.graph.GetOutgoingEdges(nodeID)
		for _, edgeID := range outEdges {
			if edge, exists := nm.query.graph.GetEdge(edgeID); exists {
				if edgeLabel == "" || edge.Label == edgeLabel {
					edges = append(edges, edgeID)
				}
			}
		}
	}

	return &EdgeTraversal{
		query: nm.query,
		edges: edges,
	}
}

func (nm *NodeMatcher) Get() []*Node {
	result := []*Node{}
	for _, nodeID := range nm.nodes {
		if node, exists := nm.query.graph.GetNode(nodeID); exists {
			result = append(result, node)
		}
	}
	return result
}

func (nm *NodeMatcher) Count() int {
	return len(nm.nodes)
}

type EdgeTraversal struct {
	query *Query
	edges []ID
}

func (et *EdgeTraversal) To() *NodeMatcher {
	nodes := []ID{}
	for _, edgeID := range et.edges {
		if edge, exists := et.query.graph.GetEdge(edgeID); exists {
			nodes = append(nodes, edge.To)
		}
	}

	return &NodeMatcher{
		query: et.query,
		nodes: nodes,
	}
}

func (et *EdgeTraversal) Get() []*Edge {
	result := []*Edge{}
	for _, edgeID := range et.edges {
		if edge, exists := et.query.graph.GetEdge(edgeID); exists {
			result = append(result, edge)
		}
	}
	return result
}

type PathFinder struct {
	graph *Graph
}

func NewPathFinder(g *Graph) *PathFinder {
	return &PathFinder{graph: g}
}

func (pf *PathFinder) ShortestPath(from, to ID) []ID {
	if from == to {
		return []ID{from}
	}

	visited := make(map[ID]bool)
	queue := [][]ID{{from}}
	visited[from] = true

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		current := path[len(path)-1]

		outEdges := pf.graph.GetOutgoingEdges(current)
		for _, edgeID := range outEdges {
			if edge, exists := pf.graph.GetEdge(edgeID); exists {
				next := edge.To
				if next == to {
					return append(path, next)
				}
				if !visited[next] {
					visited[next] = true
					newPath := make([]ID, len(path)+1)
					copy(newPath, path)
					newPath[len(path)] = next
					queue = append(queue, newPath)
				}
			}
		}
	}

	return nil
}
