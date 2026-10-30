/**
 This is the main entry point for the API server which will interact with the NEXTjs Client.
 This will also interact with multiple services via gRPC
**/

package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"time"

	pb "adventurers-inn.com/m/internal/proto"

	"github.com/gin-gonic/gin"

	"google.golang.org/grpc"
)

func main() {
	flag.Parse()

	conn, err := grpc.NewClient("localhost:50051", grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	healthClient := pb.NewCheckHealthClient(conn)
	// Create a new Gin router
	router := gin.Default()

	// Define your API routes here
	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		status, err := healthClient.Get(ctx, &pb.StatusID{Id: 1})
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"status": "unavailable", "error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": status.GetStatus()})
	})

	if err := router.Run("localhost:8080"); err != nil {
		log.Fatalf("gateway: %v", err)
	}
}
