package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"github.com/weaviate/weaviate-go-client/v4/weaviate"
	"github.com/weaviate/weaviate-go-client/v4/weaviate/filters"
	"github.com/weaviate/weaviate-go-client/v4/weaviate/graphql"
)

type ClientService struct {
	Client *weaviate.Client
}

func NewClientService() (*ClientService, error) {
	cfg := weaviate.Config{
		Host:   "localhost:8080",
		Scheme: "http",
	}
	client, err := weaviate.NewClient(cfg)
	if err != nil {
		return nil, err
	}

	return &ClientService{Client: client}, nil
}

func (s *ClientService) GenerateEmbeddings(text string) ([]float32, error) {
	payload := map[string]string{
		"model":  "nomic-embed-text",
		"prompt": text,
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post("http://localhost:11434/api/embeddings", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Embedding []float64 `json:"embedding"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	emb := make([]float32, len(result.Embedding))
	for i, v := range result.Embedding {
		emb[i] = float32(v)
	}
	return emb, nil
}

func (s *ClientService) StoreCarrierEmbedding(text string, primary_key int64) error {
	deleteErr := s.DeleteExisingEmbedding(primary_key)
	if deleteErr != nil {
		return deleteErr
	}

	carrierEmbedding, carrierEmbeddingError := s.GenerateEmbeddings(carrierText)
	if carrierEmbeddingError != nil {
		return carrierEmbeddingError
	}

	_, err := s.Client.Data().Creator().
		WithClassName("Carrier").
		WithProperties(map[string]interface{}{
			"text":        text,
			"primary_key": primary_key,
		}).
		WithVector(carrierEmbedding).
		Do(context.Background())

	return err
}

func (s *ClientService) DeleteExisingEmbedding(primary_key int64) error {
	result, err := s.Client.GraphQL().Get().
		WithClassName("Carrier").
		WithFields(graphql.Field{Name: "_additional", Fields: []graphql.Field{
			{Name: "id"},
		}}).
		WithWhere(filters.Where().
			WithPath([]string{"primary_key"}).
			WithOperator(filters.Equal).
			WithValueInt(primary_key)).
		WithLimit(1).
		Do(context.Background())
	if err != nil {
		return err
	}

	getData, ok := result.Data["Get"].(map[string]interface{})
	if !ok {
		// No "Get" field in response
		return nil
	}

	carrierData, ok := getData["Carrier"]
	if !ok || carrierData == nil {
		// No "Carrier" data returned
		return nil
	}

	dataList, ok := carrierData.([]interface{})
	if !ok || len(dataList) == 0 {
		// Carrier list is empty
		return nil
	}

	existing := dataList[0].(map[string]interface{})
	additional := existing["_additional"].(map[string]interface{})
	existingID := additional["id"].(string)

	err = s.Client.Data().Deleter().
		WithClassName("Carrier").
		WithID(existingID).
		Do(context.Background())
	if err != nil {
		return err
	}

	return nil
}

func (s *ClientService) RetrieveByQuery(query string, limit int) ([]map[string]interface{}, error) {
	embedding, err := s.GenerateEmbeddings(query)
	if err != nil {
		return nil, err
	}

	result, err := s.Client.GraphQL().Get().
		WithClassName("Carrier").
		WithFields(graphql.Field{Name: "text"}, graphql.Field{Name: "primary_key"}, graphql.Field{Name: "_additional", Fields: []graphql.Field{{Name: "distance"}}}).
		WithNearVector(s.Client.GraphQL().NearVectorArgBuilder().
			WithVector(embedding)).
		WithLimit(limit).
		Do(context.Background())
	if err != nil {
		return nil, err
	}

	data := result.Data["Get"].(map[string]interface{})["Carrier"].([]interface{})
	out := make([]map[string]interface{}, len(data))
	for i, v := range data {
		out[i] = v.(map[string]interface{})
	}

	return out, nil
}
