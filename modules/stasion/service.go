package stasion

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Fardan-Nurhidayat/mrt-schedule-api/common/client"
)

type Service interface {
	GetAllStasions() (response []StasionResponse, err error)
}

type service struct {
	client *http.Client
}

func Newservice() Service {
	return &service{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *service) GetAllStasions() ([]StasionResponse, error) {

	url := "https://beweb-dev.jakartamrt.co.id/middleware/api/datum"

	byteResponse, err := client.DoRequest(s.client, url)
	if err != nil {
		return nil, err
	}
	var payload stasionAPIResponse
	if err := json.Unmarshal(byteResponse, &payload); err != nil {
		return nil, err
	}

	response := make([]StasionResponse, 0, len(payload.Data))
	for _, item := range payload.Data {
		response = append(response, StasionResponse{
			ID:   item.ID,
			Name: item.Name,
		})
	}

	return response, nil

}
