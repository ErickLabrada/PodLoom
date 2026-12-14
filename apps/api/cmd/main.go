package main

import (
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"

	"github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure"
)

func main() {
	err := godotenv.Load("../../../.env")
	if err != nil {
		fmt.Print("Error loading .env file")
	}
	ctx := context.Background()

	container, err := infrastructure.NewContainer(ctx)

	if err != nil {
		fmt.Println("App failed to initialized:", err)
		os.Exit(1)
	}
	defer container.Close()

	api := &application{
		container: container,
	}

	h := api.mount()
	if err := api.run(h); err != nil {
		fmt.Println("An error ocuured while runing the api", err)
	}

}
