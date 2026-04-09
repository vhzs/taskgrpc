package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/vadim/taskgrpc/proto"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = "localhost:50051"
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewTaskServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	switch os.Args[1] {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("usage: client add <title> [description]")
			os.Exit(1)
		}
		desc := ""
		if len(os.Args) > 3 {
			desc = os.Args[3]
		}
		task, err := client.CreateTask(ctx, &pb.CreateTaskRequest{
			Title:       os.Args[2],
			Description: desc,
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("created: #%d %s [%s]\n", task.Id, task.Title, task.Status)

	case "list":
		filter := ""
		if len(os.Args) > 2 {
			filter = os.Args[2]
		}
		resp, err := client.ListTasks(ctx, &pb.ListTasksRequest{Status: filter})
		if err != nil {
			log.Fatal(err)
		}
		if len(resp.Tasks) == 0 {
			fmt.Println("no tasks")
			return
		}
		for _, t := range resp.Tasks {
			fmt.Printf("#%-4d [%-11s] %s\n", t.Id, t.Status, t.Title)
		}

	case "get":
		id := mustParseID(os.Args)
		task, err := client.GetTask(ctx, &pb.GetTaskRequest{Id: id})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("#%d %s\nstatus: %s\ndescription: %s\n", task.Id, task.Title, task.Status, task.Description)

	case "status":
		if len(os.Args) < 4 {
			fmt.Println("usage: client status <id> <todo|in_progress|done>")
			os.Exit(1)
		}
		id := mustParseID(os.Args)
		task, err := client.UpdateStatus(ctx, &pb.UpdateStatusRequest{
			Id:     id,
			Status: os.Args[3],
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("#%d -> %s\n", task.Id, task.Status)

	case "delete":
		id := mustParseID(os.Args)
		_, err := client.DeleteTask(ctx, &pb.DeleteTaskRequest{Id: id})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("deleted #%d\n", id)

	default:
		printUsage()
	}
}

func mustParseID(args []string) int64 {
	if len(args) < 3 {
		fmt.Println("usage: client <command> <id>")
		os.Exit(1)
	}
	id, err := strconv.ParseInt(args[2], 10, 64)
	if err != nil {
		log.Fatalf("bad id: %s", args[2])
	}
	return id
}

func printUsage() {
	fmt.Println(`usage:
  client add <title> [description]
  client list [status]
  client get <id>
  client status <id> <todo|in_progress|done>
  client delete <id>`)
}
