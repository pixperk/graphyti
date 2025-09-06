package graph

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

type Client struct {
	baseURL string
	client  *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

type CreateNodeRequest struct {
	Labels []string          `json:"labels"`
	Props  map[string]string `json:"props"`
}

type CreateEdgeRequest struct {
	From  ID                `json:"from"`
	To    ID                `json:"to"`
	Label string            `json:"label"`
	Props map[string]string `json:"props"`
}

type QueryRequest struct {
	Label string `json:"label"`
	Prop  string `json:"prop,omitempty"`
	Value string `json:"value,omitempty"`
}

func (c *Client) CreateNode(labels []string, props map[string]string) (ID, error) {
	req := CreateNodeRequest{Labels: labels, Props: props}
	data, _ := json.Marshal(req)

	resp, err := c.client.Post(c.baseURL+"/node", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("API error: %s", string(body))
	}

	var result map[string]ID
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	return result["id"], nil
}

func (c *Client) CreateEdge(from, to ID, label string, props map[string]string) (ID, error) {
	req := CreateEdgeRequest{From: from, To: to, Label: label, Props: props}
	data, _ := json.Marshal(req)

	resp, err := c.client.Post(c.baseURL+"/edge", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("API error: %s", string(body))
	}

	var result map[string]ID
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	return result["id"], nil
}

func (c *Client) GetNode(id ID) (*Node, error) {
	resp, err := c.client.Get(c.baseURL + "/node/" + strconv.FormatUint(uint64(id), 10))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("node not found")
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s", string(body))
	}

	var node Node
	if err := json.NewDecoder(resp.Body).Decode(&node); err != nil {
		return nil, err
	}

	return &node, nil
}

func (c *Client) GetEdge(id ID) (*Edge, error) {
	resp, err := c.client.Get(c.baseURL + "/edge/" + strconv.FormatUint(uint64(id), 10))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("edge not found")
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s", string(body))
	}

	var edge Edge
	if err := json.NewDecoder(resp.Body).Decode(&edge); err != nil {
		return nil, err
	}

	return &edge, nil
}

func (c *Client) DeleteNode(id ID) error {
	req, err := http.NewRequest("DELETE", c.baseURL+"/node/"+strconv.FormatUint(uint64(id), 10), nil)
	if err != nil {
		return err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %s", string(body))
	}

	return nil
}

func (c *Client) DeleteEdge(id ID) error {
	req, err := http.NewRequest("DELETE", c.baseURL+"/edge/"+strconv.FormatUint(uint64(id), 10), nil)
	if err != nil {
		return err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %s", string(body))
	}

	return nil
}

func (c *Client) Query(label, prop, value string) ([]*Node, error) {
	req := QueryRequest{Label: label, Prop: prop, Value: value}
	data, _ := json.Marshal(req)

	resp, err := c.client.Post(c.baseURL+"/query", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s", string(body))
	}

	var nodes []*Node
	if err := json.NewDecoder(resp.Body).Decode(&nodes); err != nil {
		return nil, err
	}

	return nodes, nil
}

func (c *Client) ShortestPath(from, to ID) ([]ID, error) {
	url := fmt.Sprintf("%s/path?from=%d&to=%d", c.baseURL, from, to)
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s", string(body))
	}

	var result map[string][]ID
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result["path"], nil
}

func (c *Client) Save(filename string) error {
	url := c.baseURL + "/save"
	if filename != "" {
		url += "?file=" + filename
	}

	resp, err := c.client.Post(url, "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %s", string(body))
	}

	return nil
}

func (c *Client) Load(filename string) error {
	url := c.baseURL + "/load"
	if filename != "" {
		url += "?file=" + filename
	}

	resp, err := c.client.Post(url, "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %s", string(body))
	}

	return nil
}
