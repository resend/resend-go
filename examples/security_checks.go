package examples

import (
	"context"
	"fmt"
	"os"

	"github.com/resend/resend-go/v4"
)

func securityChecksExample() {
	ctx := context.TODO()
	apiKey := os.Getenv("RESEND_API_KEY")

	client := resend.NewClient(apiKey)

	checks, err := client.SecurityChecks.ListWithContext(ctx)
	if err != nil {
		panic(err)
	}
	for _, check := range checks.Data {
		fmt.Printf("%s: %s (%d findings)\n", check.Id, check.Status, check.FindingCount)
	}

	check, err := client.SecurityChecks.GetWithContext(ctx, resend.SecurityCheckIdSdksUpToDate)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s: %s\n", check.Title, check.Description)

	recheck, err := client.SecurityChecks.RecheckWithContext(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Recheck requested: %s\n", recheck.Object)
}
