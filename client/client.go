package main

import (
	"context"
	"log"
	"time"

	pb "grpc-student/studentpb"

	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Could not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewStudentServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	log.Println("--- Calling GetStudent ---")
	res, err := client.GetStudent(ctx, &pb.StudentRequest{Id: 101})
	if err != nil {
		log.Fatalf("Error calling GetStudent: %v", err)
	}

	log.Printf("Student Info: ID=%d, Name=%s, Major=%s, Email=%s, Phone=%s",
		res.Id, res.Name, res.Major, res.Email, res.Phone)

	log.Println("\n--- Calling ListStudents ---")
	listRes, err := client.ListStudents(ctx, &pb.Empty{})
	if err != nil {
		log.Fatalf("Error calling ListStudents: %v", err)
	}

	log.Printf("Total students found: %d", len(listRes.GetStudents()))
	for _, s := range listRes.GetStudents() {
		log.Printf("- [%d] %s (Major: %s, Phone: %s)", s.Id, s.Name, s.Major, s.Phone)
	}
}
