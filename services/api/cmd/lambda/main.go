// Command lambda runs the same handler behind an AWS Lambda Function URL (TR-4).
package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"

	"eventsnap/api/internal/config"
	"eventsnap/api/internal/httpapi"
)

func main() {
	cfg := config.Load()
	handler := httpapi.NewFromConfig(cfg)
	lambda.Start(httpadapter.NewV2(handler).ProxyWithContext)
}
