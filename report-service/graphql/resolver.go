package graphql

import "encoding/json"

type Resolver struct{}

type Report struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data string `json:"data"`
}

func (r *Resolver) DailyReport() Report {
	return Report{ID: "1", Type: "daily", Data: "{}"}
}

func (r *Resolver) SalesReport() Report {
	return Report{ID: "2", Type: "sales", Data: "{}"}
}

func HandleQuery(query string) ([]byte, error) {
	r := &Resolver{}
	result := map[string]interface{}{
		"dailyReport": r.DailyReport(),
		"salesReport": r.SalesReport(),
	}
	return json.Marshal(map[string]interface{}{"data": result})
}
