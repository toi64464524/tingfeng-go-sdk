package main

import (
	"context"
	"fmt"
	"log"
	"os"
	tf "github.com/toi64464524/tingfeng-go-sdk"
)

func main() {
	client, err := tf.New(os.Getenv("TF_BASE_URL"), os.Getenv("TF_API_KEY_ID"), os.Getenv("TF_API_SECRET"))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.App(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result["app"].(tf.Data)["id"])
}
