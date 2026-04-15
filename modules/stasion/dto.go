package stasion

// dto.go
type Stasion struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type StasionResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type stasionAPIResponse struct {
	Data []Stasion `json:"data"`
}
