package main

import (
	"fmt"
	"log"
	"time"

	"github.com/pixperk/graphyti/internal/graph"
)

func main() {
	fmt.Println("Testing GraphyTi API...")

	client := graph.NewClient("http://localhost:8080")

	time.Sleep(1 * time.Second)

	fmt.Println("\nCreating nodes...")
	alice, err := client.CreateNode([]string{"Person"}, map[string]string{
		"name": "Alice",
		"age":  "30",
		"city": "New York",
		"role": "Engineer",
	})
	if err != nil {
		log.Fatal("Error creating Alice:", err)
	}

	bob, err := client.CreateNode([]string{"Person"}, map[string]string{
		"name": "Bob",
		"age":  "25",
		"city": "San Francisco",
		"role": "Designer",
	})
	if err != nil {
		log.Fatal("Error creating Bob:", err)
	}

	company, err := client.CreateNode([]string{"Company"}, map[string]string{
		"name":     "TechCorp",
		"industry": "Technology",
	})
	if err != nil {
		log.Fatal("Error creating Company:", err)
	}

	fmt.Printf("Created nodes: Alice=%d, Bob=%d, Company=%d\n", alice, bob, company)

	fmt.Println("\nCreating relationships...")
	knows, err := client.CreateEdge(alice, bob, "KNOWS", map[string]string{
		"since": "2020",
		"type":  "friend",
	})
	if err != nil {
		log.Fatal("Error creating KNOWS edge:", err)
	}

	worksAt1, err := client.CreateEdge(alice, company, "WORKS_AT", map[string]string{
		"role":       "Engineer",
		"department": "Backend",
	})
	if err != nil {
		log.Fatal("Error creating WORKS_AT edge for Alice:", err)
	}

	worksAt2, err := client.CreateEdge(bob, company, "WORKS_AT", map[string]string{
		"role":       "Designer",
		"department": "Frontend",
	})
	if err != nil {
		log.Fatal("Error creating WORKS_AT edge for Bob:", err)
	}

	fmt.Printf("Created edges: %d, %d, %d\n", knows, worksAt1, worksAt2)

	fmt.Println("\nQuerying data...")

	persons, err := client.Query("Person", "", "")
	if err != nil {
		log.Fatal("Error querying persons:", err)
	}
	fmt.Printf("Found %d persons:\n", len(persons))
	for _, person := range persons {
		fmt.Printf("  - ID: %d, Name: %s, Age: %s\n", person.ID, person.Props["name"], person.Props["age"])
	}

	engineers, err := client.Query("Person", "role", "Engineer")
	if err != nil {
		log.Fatal("Error querying engineers:", err)
	}
	fmt.Printf("Found %d engineers\n", len(engineers))

	fmt.Println("\nFinding shortest path...")
	path, err := client.ShortestPath(alice, company)
	if err != nil {
		log.Fatal("Error finding path:", err)
	}

	if path != nil {
		fmt.Printf("Shortest path from Alice to Company: %v\n", path)
	} else {
		fmt.Println("No path found")
	}

	fmt.Println("\nTesting node retrieval...")
	retrievedAlice, err := client.GetNode(alice)
	if err != nil {
		log.Fatal("Error retrieving Alice:", err)
	}
	fmt.Printf("Retrieved Alice: %+v\n", retrievedAlice)

	fmt.Println("\nSaving graph...")
	err = client.Save("test_graph.json")
	if err != nil {
		log.Fatal("Error saving graph:", err)
	}
	fmt.Println("Graph saved successfully!")

	fmt.Println("\nAll tests completed successfully!")
}
