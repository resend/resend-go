package examples

import (
	"context"
	"fmt"
	"os"

	"github.com/resend/resend-go/v4"
)

// audiencesExample demonstrates the deprecated Audiences API
// Note: This is maintained for backward compatibility. New code should use Segments instead.
func audiencesExample() {
	ctx := context.TODO()
	apiKey := os.Getenv("RESEND_API_KEY")

	client := resend.NewClient(apiKey)

	// Create Audience params
	// Note: Audiences API internally calls the Segments API
	params := &resend.CreateAudienceRequest{
		Name: "New Audience",
	}

	audience, err := client.Audiences.CreateWithContext(ctx, params)
	if err != nil {
		panic(err)
	}
	fmt.Println("Created audience with entry id: " + audience.Id)

	// Get
	retrievedAudience, err := client.Audiences.GetWithContext(ctx, "78b8d3bc-a55a-45a3-aee6-6ec0a5e13d7e")
	if err != nil {
		panic(err)
	}
	fmt.Printf("\nRetrieved audience: %v\n", retrievedAudience)

	// List
	limit := 100
	audiences, err := client.Audiences.ListWithOptions(ctx, &resend.ListOptions{Limit: &limit})
	if err != nil {
		panic(err)
	}
	fmt.Printf("First page: %d audiences (more: %v)\n", len(audiences.Data), audiences.HasMore)

	// Remove
	removed, err := client.Audiences.RemoveWithContext(ctx, audience.Id)
	if err != nil {
		panic(err)
	}
	println(removed.Deleted)
}
