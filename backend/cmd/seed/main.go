package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/mantrastra-567/skillforge-lms/config"
	"github.com/mantrastra-567/skillforge-lms/seed"
)

func main() {
	reset := flag.Bool("reset", false, "Drop and re-seed the competition dataset")
	flag.Parse()

	config.Load()
	if err := config.ConnectDB(); err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := seed.SeedAll(ctx, config.MongoDB, *reset); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Seed completed (reset =", *reset, ")")
}
