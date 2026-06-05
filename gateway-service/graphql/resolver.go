package graphql

import "encoding/json"

type Resolver struct{}

type Product struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Order struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

func (r *Resolver) Products() []Product {
	return []Product{{ID: "1", Name: "Sample Product"}}
}

func (r *Resolver) Orders() []Order {
	return []Order{{ID: "1", Status: "pending"}}
}

func (r *Resolver) Users() []User {
	return []User{{ID: "1", Email: "user@example.com"}}
}

func HandleQuery(query string) ([]byte, error) {
	r := &Resolver{}
	// Minimal query dispatch
	result := map[string]interface{}{
		"products": r.Products(),
		"orders":   r.Orders(),
		"users":    r.Users(),
	}
	return json.Marshal(map[string]interface{}{"data": result})
}
