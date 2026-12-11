package examples

import (
	"context"
	"fmt"
	"os"

	"github.com/resend/resend-go/v4"
)

func apiKeysExample() {
	ctx := context.TODO()
	apiKey := os.Getenv("RESEND_API_KEY")

	client := resend.NewClient(apiKey)

	// Create API Key
	params := &resend.CreateApiKeyRequest{
		Name: "nice api key",
	}

	resp, err := client.ApiKeys.CreateWithContext(ctx, params)
	if err != nil {
		panic(err)
	}
	fmt.Println("Created API Key id: " + resp.Id)
	fmt.Println("Token: " + resp.Token)

	// List
	limit := 100
	apiKeys, err := client.ApiKeys.ListWithOptions(ctx, &resend.ListOptions{Limit: &limit})
	if err != nil {
		panic(err)
	}
	fmt.Printf("First page: %d api keys (more: %v)\n", len(apiKeys.Data), apiKeys.HasMore)

	// Update
	updateParams := &resend.UpdateApiKeyRequest{
		Name: "nicer api key",
	}
	updateResp, err := client.ApiKeys.UpdateWithContext(ctx, resp.Id, updateParams)
	if err != nil {
		panic(err)
	}
	fmt.Println("Updated API Key id: " + updateResp.Id)

	// Delete
	_, err = client.ApiKeys.RemoveWithContext(ctx, resp.Id)
	if err != nil {
		panic(err)
	}
	println("deleted api key id: " + resp.Id)
}
