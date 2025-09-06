package graph

import (
	"encoding/json"
	"os"
)

type GraphData struct {
	Nodes      map[ID]*Node `json:"nodes"`
	Edges      map[ID]*Edge `json:"edges"`
	NextNodeID ID           `json:"nextNodeID"`
	NextEdgeID ID           `json:"nextEdgeID"`
}

func (g *Graph) SaveToFile(filename string) error {
	g.mu.RLock()
	defer g.mu.RUnlock()

	data := GraphData{
		Nodes:      g.nodes,
		Edges:      g.edges,
		NextNodeID: g.nextNodeID,
		NextEdgeID: g.nextEdgeID,
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func (g *Graph) LoadFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var data GraphData
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return err
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	g.nodes = data.Nodes
	g.edges = data.Edges
	g.nextNodeID = data.NextNodeID
	g.nextEdgeID = data.NextEdgeID

	g.outAdj = make(map[ID][]ID)
	g.inAdj = make(map[ID][]ID)
	g.labelIndex = make(map[string]map[ID]struct{})
	g.propIndex = make(map[string]map[string]map[string]map[ID]struct{})

	for nodeID := range g.nodes {
		g.outAdj[nodeID] = []ID{}
		g.inAdj[nodeID] = []ID{}
	}

	for _, edge := range g.edges {
		g.outAdj[edge.From] = append(g.outAdj[edge.From], edge.ID)
		g.inAdj[edge.To] = append(g.inAdj[edge.To], edge.ID)
	}

	for nodeID, node := range g.nodes {
		for label := range node.Labels {
			if g.labelIndex[label] == nil {
				g.labelIndex[label] = make(map[ID]struct{})
			}
			g.labelIndex[label][nodeID] = struct{}{}

			for prop, value := range node.Props {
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
	}

	return nil
}
