package main

import (
	"fmt"
	"github.com/aws/aws-lambda-go/lambda"
)

// 1. Fixed the JSON tags (removed spaces and special characters)
type MyEvent struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type MyResponse struct {
	Message string `json:"answer"`
}

func HandleLambdaEvent(event MyEvent) (MyResponse, error) {
	// 2. Fixed struct initialization syntax (uses curly braces {})
	return MyResponse{Message: fmt.Sprintf("%s is %d years old!", event.Name, event.Age)}, nil
}

func main() {
	// 3. This prints to CloudWatch logs before the Lambda loop starts
	fmt.Println("Hey Lambda initialization...")
	lambda.Start(HandleLambdaEvent)
}