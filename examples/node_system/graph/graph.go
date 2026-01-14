package graph

import (
	"encoding/json"
	"fmt"
)

// NodeType represents the type of a node in the graph
type NodeType string

const (
	NodeTypeComponent NodeType = "component" // Functions creating SDF objects
	NodeTypeTransform NodeType = "transform" // Transforms
	NodeTypeBoolean   NodeType = "boolean"   // Boolean operations
	NodeTypeRender    NodeType = "render"    // Render operations
	NodeTypeParameter NodeType = "parameter" // Global parameters
)

// ParamInfo describes a parameter for a node
type ParamInfo struct {
	Name     string      `json:"name"`
	Type     string      `json:"type"`     // "float64", "int", "string", "bool"
	Value    interface{} `json:"value"`
	Min      *float64    `json:"min,omitempty"`
	Max      *float64    `json:"max,omitempty"`
	Default  interface{} `json:"default"`
	Required bool        `json:"required"`
}

// Node represents a single node in the graph
type Node struct {
	ID       string                 `json:"id"`
	Type     NodeType               `json:"type"`
	Name     string                 `json:"name"`     // Function/operation name
	Params   map[string]*ParamInfo  `json:"params"`
	Inputs   []string               `json:"inputs"`   // IDs of input nodes
	Outputs  []string               `json:"outputs"`  // IDs of output nodes
	SourcePos string                `json:"sourcePos"` // Position in source file
	Metadata map[string]interface{} `json:"metadata"` // Additional info
}

// UpdateParam updates a parameter value
func (n *Node) UpdateParam(name string, value interface{}) error {
	if n.Params == nil {
		n.Params = make(map[string]*ParamInfo)
	}

	param, exists := n.Params[name]
	if !exists {
		return fmt.Errorf("parameter %s not found", name)
	}

	param.Value = value
	return nil
}

// GetParam returns a parameter value
func (n *Node) GetParam(name string) (interface{}, error) {
	if n.Params == nil {
		return nil, fmt.Errorf("no parameters defined")
	}

	param, exists := n.Params[name]
	if !exists {
		return nil, fmt.Errorf("parameter %s not found", name)
	}

	return param.Value, nil
}

// Graph represents the complete node graph
type Graph struct {
	Nodes      map[string]*Node       `json:"nodes"`
	RootNode   string                  `json:"rootNode"` // Entry point (usually render node)
	SourceFile string                  `json:"sourceFile"`
	Metadata   map[string]interface{}  `json:"metadata"`
}

// NewGraph creates a new empty graph
func NewGraph() *Graph {
	return &Graph{
		Nodes:    make(map[string]*Node),
		Metadata: make(map[string]interface{}),
	}
}

// AddNode adds a node to the graph
func (g *Graph) AddNode(node *Node) {
	g.Nodes[node.ID] = node
}

// GetNode returns a node by ID
func (g *Graph) GetNode(id string) (*Node, error) {
	node, exists := g.Nodes[id]
	if !exists {
		return nil, fmt.Errorf("node %s not found", id)
	}
	return node, nil
}

// RemoveNode removes a node from the graph
func (g *Graph) RemoveNode(id string) error {
	node, exists := g.Nodes[id]
	if !exists {
		return fmt.Errorf("node %s not found", id)
	}

	// Remove connections
	for _, inputID := range node.Inputs {
		if inputNode, err := g.GetNode(inputID); err == nil {
			inputNode.Outputs = removeString(inputNode.Outputs, id)
		}
	}
	for _, outputID := range node.Outputs {
		if outputNode, err := g.GetNode(outputID); err == nil {
			outputNode.Inputs = removeString(outputNode.Inputs, id)
		}
	}

	delete(g.Nodes, id)
	return nil
}

// Connect connects two nodes
func (g *Graph) Connect(sourceID, targetID string) error {
	sourceNode, err := g.GetNode(sourceID)
	if err != nil {
		return err
	}
	targetNode, err := g.GetNode(targetID)
	if err != nil {
		return err
	}

	// Check if already connected
	if containsString(targetNode.Inputs, sourceID) {
		return nil
	}

	targetNode.Inputs = append(targetNode.Inputs, sourceID)
	sourceNode.Outputs = append(sourceNode.Outputs, targetID)
	return nil
}

// Disconnect disconnects two nodes
func (g *Graph) Disconnect(sourceID, targetID string) error {
	sourceNode, err := g.GetNode(sourceID)
	if err != nil {
		return err
	}
	targetNode, err := g.GetNode(targetID)
	if err != nil {
		return err
	}

	targetNode.Inputs = removeString(targetNode.Inputs, sourceID)
	sourceNode.Outputs = removeString(sourceNode.Outputs, targetID)
	return nil
}

// UpdateNodeParam updates a parameter in a node
func (g *Graph) UpdateNodeParam(nodeID, param string, value interface{}) error {
	node, err := g.GetNode(nodeID)
	if err != nil {
		return err
	}
	return node.UpdateParam(param, value)
}

// GetNodeParam returns a parameter from a node
func (g *Graph) GetNodeParam(nodeID, param string) (interface{}, error) {
	node, err := g.GetNode(nodeID)
	if err != nil {
		return nil, err
	}
	return node.GetParam(param)
}

// GetRenderNodes returns all render nodes in the graph
func (g *Graph) GetRenderNodes() []*Node {
	var renderNodes []*Node
	for _, node := range g.Nodes {
		if node.Type == NodeTypeRender {
			renderNodes = append(renderNodes, node)
		}
	}
	return renderNodes
}

// GetComponents returns all component nodes in topological order
func (g *Graph) GetComponents() ([]*Node, error) {
	return g.topologicalSort(NodeTypeComponent)
}

// GetParameterNodes returns all parameter nodes
func (g *Graph) GetParameterNodes() []*Node {
	var paramNodes []*Node
	for _, node := range g.Nodes {
		if node.Type == NodeTypeParameter {
			paramNodes = append(paramNodes, node)
		}
	}
	return paramNodes
}

// topologicalSort returns nodes in topological order
func (g *Graph) topologicalSort(nodeType NodeType) ([]*Node, error) {
	var result []*Node
	visited := make(map[string]bool)
	tempVisited := make(map[string]bool)

	for _, node := range g.Nodes {
		if node.Type == nodeType && !visited[node.ID] {
			if err := g.visitNode(node, visited, tempVisited, &result); err != nil {
				return nil, err
			}
		}
	}

	return result, nil
}

func (g *Graph) visitNode(node *Node, visited, tempVisited map[string]bool, result *[]*Node) error {
	if tempVisited[node.ID] {
		return fmt.Errorf("cycle detected involving node %s", node.ID)
	}
	if visited[node.ID] {
		return nil
	}

	tempVisited[node.ID] = true

	for _, inputID := range node.Inputs {
		inputNode, err := g.GetNode(inputID)
		if err != nil {
			continue
		}
		if err := g.visitNode(inputNode, visited, tempVisited, result); err != nil {
			return err
		}
	}

	delete(tempVisited, node.ID)
	visited[node.ID] = true
	*result = append(*result, node)
	return nil
}

// ToJSON serializes the graph to JSON
func (g *Graph) ToJSON() ([]byte, error) {
	return json.MarshalIndent(g, "", "  ")
}

// FromJSON deserializes JSON to a graph
func FromJSON(data []byte) (*Graph, error) {
	var graph Graph
	if err := json.Unmarshal(data, &graph); err != nil {
		return nil, err
	}
	return &graph, nil
}

// Helper functions
func removeString(slice []string, s string) []string {
	for i, v := range slice {
		if v == s {
			return append(slice[:i], slice[i+1:]...)
		}
	}
	return slice
}

func containsString(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}
