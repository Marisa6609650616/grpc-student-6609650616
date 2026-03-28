package main

import (
	"context"
	"log"
	"net"

	pb "grpc-student/studentpb" // ชื่อ module ต้องตรงกับใน go.mod

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedStudentServiceServer
}

// Task 1 & 2
func (s *server) GetStudent(ctx context.Context, req *pb.StudentRequest) (*pb.StudentResponse, error) {
	log.Printf("Received request for student ID: %d", req.Id)
	return &pb.StudentResponse{
		Id:    req.Id,
		Name:  "Marisa Chanthong",
		Major: "Computer Science",
		Email: "marisa.chant@dome.tu.ac.th",
		Phone: "090-907-6262",
	}, nil
}

// Task 1: ListStudents
func (s *server) ListStudents(ctx context.Context, req *pb.Empty) (*pb.StudentListResponse, error) {
	log.Println("Received request for ListStudents")

	students := []*pb.StudentResponse{
		{Id: 101, Name: "Maysinee Chanthong", Major: "CS", Email: "Maysinee.chan@dome.tu.ac.th", Phone: "081-xxx"},
		{Id: 102, Name: "Marisa Chanthong", Major: "CS", Email: "marisa.chant@dome.tu.ac.th", Phone: "090-xxx"},
	}

	return &pb.StudentListResponse{
		Students: students,
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterStudentServiceServer(grpcServer, &server{})

	log.Println("gRPC Server running on port 50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
