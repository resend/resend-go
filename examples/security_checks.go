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
	fmt.Printf("%s: %s\n", check.Name, check.Description)

	findings, err := client.SecurityChecks.ListFindingsWithContext(ctx, check.Id)
	if err != nil {
		panic(err)
	}
	for _, finding := range findings.Data {
		fmt.Printf("%s: %s\n", finding.Id, finding.Name)
	}

	recheck, err := client.SecurityChecks.RecheckWithContext(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Recheck requested: %s\n", recheck.Object)
}
