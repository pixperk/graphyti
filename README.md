# Graphyti

[![Go Version](https://img.shields.io/badge/Go-1.23.6-blue.svg)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**Graphyti** is a lightweight, in-memory graph database written in Go. This toy project demonstrates fundamental graph database concepts including node and edge management, property indexing, graph traversal, and persistence.

## API Reference

### Nodes

#### Create Node
```http
POST /node
Content-Type: application/json

{
  "labels": ["Person"],
  "props": {
    "name": "Alice",
    "age": "30"
  }
}
```

#### Get Node
```http
GET /node/{id}
```

#### Delete Node
```http
DELETE /node/{id}
```

### Edges

#### Create Edge
```http
POST /edge
Content-Type: application/json

{
  "from": 1,
  "to": 2,
  "label": "KNOWS",
  "props": {
    "since": "2020"
  }
}
```

#### Get Edge
```http
GET /edge/{id}
```

#### Delete Edge
```http
DELETE /edge/{id}
```

### Querying

#### Query Nodes
```http
POST /query
Content-Type: application/json

{
  "label": "Person",
  "prop": "name",
  "value": "Alice"
}
```

#### Find Shortest Path
```http
GET /path?from={nodeId}&to={nodeId}
```

### Persistence

#### Save Graph
```http
POST /save?file=my_graph.json
```

#### Load Graph
```http
POST /load?file=my_graph.json
```

## Features

- **In-Memory Graph Storage**: Fast node and edge operations with efficient adjacency lists
- **Property Indexing**: Optimized lookups by node labels and properties
- **RESTful API**: Complete HTTP API for all graph operations
- **Graph Traversal**: Built-in shortest path algorithms and query capabilities
- **Persistence**: Save and load graphs to/from JSON files
- **Thread-Safe**: Concurrent access protection with read-write mutexes
- **Go Client Library**: Type-safe client for easy integration

## Quick Start

### Prerequisites

- Go 1.23.6 or later

### Installation

```bash
git clone https://github.com/pixperk/graphyti.git
cd graphyti
```

### Running the Server

```bash
go run main.go
```

The server will start on `http://localhost:8080`

### Running the Demo

In a separate terminal:

```bash
go run cmd/test/demo.go
```

This will demonstrate creating nodes, edges, querying data, and finding shortest paths.

## Go Client Usage

```go
package main

import (
    "fmt"
    "log"
    "github.com/pixperk/graphyti/internal/graph"
)

func main() {
    client := graph.NewClient("http://localhost:8080")
    
    // Create nodes
    alice, err := client.CreateNode([]string{"Person"}, map[string]string{
        "name": "Alice",
        "age":  "30",
    })
    if err != nil {
        log.Fatal(err)
    }
    
    bob, err := client.CreateNode([]string{"Person"}, map[string]string{
        "name": "Bob",
        "age":  "25",
    })
    if err != nil {
        log.Fatal(err)
    }
    
    // Create relationship
    _, err = client.CreateEdge(alice, bob, "KNOWS", map[string]string{
        "since": "2020",
    })
    if err != nil {
        log.Fatal(err)
    }
    
    // Query nodes
    persons, err := client.Query("Person", "", "")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Found %d persons\n", len(persons))
    
    // Find shortest path
    path, err := client.ShortestPath(alice, bob)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Shortest path: %v\n", path)
}
```

## Architecture

```
graphyti/
├── cmd/
│   └── test/
│       └── demo.go          # Demo application
├── internal/
│   └── graph/
│       ├── client.go        # HTTP client library
│       ├── data.go          # Core graph data structures
│       ├── persistence.go   # Save/load functionality
│       └── query.go         # Query engine & path finding
├── main.go                  # HTTP server
└── go.mod
```

### Core Components

- **Graph**: Thread-safe in-memory graph with adjacency lists
- **Node**: Entities with labels and properties
- **Edge**: Relationships between nodes with labels and properties
- **Query Engine**: Pattern matching and filtering
- **Path Finder**: Breadth-first search for shortest paths
- **Persistence**: JSON serialization for graph state

## Use Cases

This toy project demonstrates concepts useful for:

- **Social Networks**: Model users and their relationships
- **Knowledge Graphs**: Represent entities and their connections
- **Recommendation Systems**: Analyze user-item relationships
- **Network Analysis**: Study connections and paths
- **Data Modeling**: Prototype graph-based data structures

## Example Scenarios

### Social Network
```json
// Create users
POST /node {"labels": ["Person"], "props": {"name": "Alice", "city": "NYC"}}
POST /node {"labels": ["Person"], "props": {"name": "Bob", "city": "SF"}}

// Create friendship
POST /edge {"from": 1, "to": 2, "label": "FRIENDS", "props": {"since": "2020"}}

// Find all people in NYC
POST /query {"label": "Person", "prop": "city", "value": "NYC"}
```

### Knowledge Graph
```json
// Create entities
POST /node {"labels": ["Company"], "props": {"name": "TechCorp", "industry": "Tech"}}
POST /node {"labels": ["Person"], "props": {"name": "Alice", "role": "Engineer"}}

// Create employment relationship
POST /edge {"from": 2, "to": 1, "label": "WORKS_AT", "props": {"department": "Backend"}}
```

## Testing

The project includes a comprehensive demo that tests all functionality:

```bash
go run cmd/test/demo.go
```

This demo:
1. Creates sample nodes (people and companies)
2. Establishes relationships between them
3. Performs various queries
4. Finds shortest paths
5. Tests persistence features

## Limitations

As a toy project, Graphyti has several limitations:

- **In-Memory Only**: No persistent storage by default
- **Simple Indexing**: Basic property indexing without advanced optimizations
- **No Transactions**: No ACID transaction support
- **Limited Query Language**: Basic pattern matching only
- **No Clustering**: Single-node deployment only
- **No Authentication**: No security features

## Future Enhancements

Potential improvements for learning purposes:

- [ ] More sophisticated query language (Cypher-like)
- [ ] Graph algorithms (PageRank, community detection)
- [ ] Persistent storage backends (disk-based)
- [ ] Graph visualization endpoints
- [ ] Batch operations
- [ ] Schema validation
- [ ] Performance benchmarks
- [ ] Docker containerization

## License

This project is open source and available under the MIT License.

## Contributing

This is a toy project for educational purposes. Feel free to:

- Fork and experiment
- Submit issues and suggestions
- Create pull requests for improvements
- Use as a learning reference

## Learning Resources

If you're interested in graph databases, check out:

- [Neo4j Documentation](https://neo4j.com/docs/)
- [Graph Databases by Ian Robinson](https://neo4j.com/graph-databases-book/)
- [Introduction to Graph Theory](https://en.wikipedia.org/wiki/Graph_theory)

---

*Built with love in Go for learning graph database concepts*
