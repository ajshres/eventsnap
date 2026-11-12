// Command lambda runs the same handler behind an AWS Lambda Function URL (TR-4).
package main

import (
	"log"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"

	"eventsnap/api/internal/app"
	"eventsnap/api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	handler, err := app.Build(cfg)
	if err != nil {
		log.Fatal(err)
	}
	lambda.Start(httpadapter.NewV2(handler).ProxyWithContext)
}
