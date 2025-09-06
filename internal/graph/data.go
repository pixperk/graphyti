package graph

import (
	"fmt"
	"sync"
)

type ID uint64

type Node struct {
	ID     ID
	Labels map[string]struct{}
	Props  map[string]string
}

type Edge struct {
	ID    ID
	From  ID
	To    ID
	Label string
	Props map[string]string
}

type Graph struct {
	mu sync.RWMutex

	nodes map[ID]*Node
	edges map[ID]*Edge

	outAdj map[ID][]ID
	inAdj  map[ID][]ID

	labelIndex map[string]map[ID]struct{}
	propIndex  map[string]map[string]map[string]map[ID]struct{}

	nextNodeID ID
	nextEdgeID ID
}

func NewGraph() *Graph {
	return &Graph{
		nodes:      make(map[ID]*Node),
		edges:      make(map[ID]*Edge),
		outAdj:     make(map[ID][]ID),
		inAdj:      make(map[ID][]ID),
		labelIndex: make(map[string]map[ID]struct{}),
		propIndex:  make(map[string]map[string]map[string]map[ID]struct{}),
		nextNodeID: 1,
		nextEdgeID: 1,
	}
}

func (g *Graph) CreateNode(labels []string, props map[string]string) ID {
	g.mu.Lock()
	defer g.mu.Unlock()

	nodeID := g.nextNodeID
	g.nextNodeID++

	labelSet := make(map[string]struct{})
	for _, label := range labels {
		labelSet[label] = struct{}{}
	}

	if props == nil {
		props = make(map[string]string)
	}

	node := &Node{
		ID:     nodeID,
		Labels: labelSet,
		Props:  props,
	}

	g.nodes[nodeID] = node
	g.outAdj[nodeID] = []ID{}
	g.inAdj[nodeID] = []ID{}

	for label := range labelSet {
		if g.labelIndex[label] == nil {
			g.labelIndex[label] = make(map[ID]struct{})
		}
		g.labelIndex[label][nodeID] = struct{}{}

		for prop, value := range props {
			if g.propIndex[label] == nil {
				g.propIndex[label] = make(map[string]map[string]map[ID]struct{})
			}
			if g.propIndex[label][prop] == nil {
				g.propIndex[label][prop] = make(map[string]map[ID]struct{})
			}
			if g.propIndex[label][prop][value] == nil {
				g.propIndex[label][prop][value] = make(map[ID]struct{})
			}
			g.propIndex[label][prop][value][nodeID] = struct{}{}
		}
	}

	return nodeID
}

func (g *Graph) CreateEdge(from, to ID, label string, props map[string]string) (ID, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, exists := g.nodes[from]; !exists {
		return 0, fmt.Errorf("from node %d does not exist", from)
	}
	if _, exists := g.nodes[to]; !exists {
		return 0, fmt.Errorf("to node %d does not exist", to)
	}

	edgeID := g.nextEdgeID
	g.nextEdgeID++

	if props == nil {
		props = make(map[string]string)
	}

	edge := &Edge{
		ID:    edgeID,
		From:  from,
		To:    to,
		Label: label,
		Props: props,
	}

	g.edges[edgeID] = edge
	g.outAdj[from] = append(g.outAdj[from], edgeID)
	g.inAdj[to] = append(g.inAdj[to], edgeID)

	return edgeID, nil
}

func (g *Graph) GetNode(nodeID ID) (*Node, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	node, exists := g.nodes[nodeID]
	return node, exists
}

func (g *Graph) GetEdge(edgeID ID) (*Edge, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	edge, exists := g.edges[edgeID]
	return edge, exists
}

func (g *Graph) DeleteNode(nodeID ID) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	node, exists := g.nodes[nodeID]
	if !exists {
		return fmt.Errorf("node %d does not exist", nodeID)
	}

	allEdges := append(g.outAdj[nodeID], g.inAdj[nodeID]...)
	for _, edgeID := range allEdges {
		g.deleteEdgeInternal(edgeID)
	}

	for label := range node.Labels {
		delete(g.labelIndex[label], nodeID)
		if len(g.labelIndex[label]) == 0 {
			delete(g.labelIndex, label)
		}

		for prop, value := range node.Props {
			if g.propIndex[label] != nil && g.propIndex[label][prop] != nil {
				delete(g.propIndex[label][prop][value], nodeID)
				if len(g.propIndex[label][prop][value]) == 0 {
					delete(g.propIndex[label][prop], value)
				}
			}
		}
	}

	delete(g.nodes, nodeID)
	delete(g.outAdj, nodeID)
	delete(g.inAdj, nodeID)

	return nil
}

func (g *Graph) DeleteEdge(edgeID ID) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.deleteEdgeInternal(edgeID)
}

func (g *Graph) deleteEdgeInternal(edgeID ID) error {
	edge, exists := g.edges[edgeID]
	if !exists {
		return fmt.Errorf("edge %d does not exist", edgeID)
	}

	g.outAdj[edge.From] = removeID(g.outAdj[edge.From], edgeID)
	g.inAdj[edge.To] = removeID(g.inAdj[edge.To], edgeID)
	delete(g.edges, edgeID)

	return nil
}

func (g *Graph) FindNodesByLabel(label string) []ID {
	g.mu.RLock()
	defer g.mu.RUnlock()

	result := []ID{}
	if nodes, exists := g.labelIndex[label]; exists {
		for nodeID := range nodes {
			result = append(result, nodeID)
		}
	}
	return result
}

func (g *Graph) FindNodesByProperty(label, prop, value string) []ID {
	g.mu.RLock()
	defer g.mu.RUnlock()

	result := []ID{}
	if g.propIndex[label] != nil &&
		g.propIndex[label][prop] != nil &&
		g.propIndex[label][prop][value] != nil {
		for nodeID := range g.propIndex[label][prop][value] {
			result = append(result, nodeID)
		}
	}
	return result
}

func (g *Graph) GetOutgoingEdges(nodeID ID) []ID {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return append([]ID{}, g.outAdj[nodeID]...)
}

func (g *Graph) GetIncomingEdges(nodeID ID) []ID {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return append([]ID{}, g.inAdj[nodeID]...)
}

func removeID(slice []ID, id ID) []ID {
	for i, v := range slice {
		if v == id {
			return append(slice[:i], slice[i+1:]...)
		}
	}
	return slice
}
