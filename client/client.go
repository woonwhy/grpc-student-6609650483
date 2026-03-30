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

	res, err := client.GetStudent(ctx, &pb.StudentRequest{
		Id: 101,
	})

	if err != nil {
		log.Fatalf("Error calling GetStudent: %v", err)
	}

	log.Printf("Student Info:")
	log.Printf("ID: %d", res.Id)
	log.Printf("Name: %s", res.Name)
	log.Printf("Major: %s", res.Major)
	log.Printf("Email: %s", res.Email)
        log.Printf("Phone: %s", res.Phone)

        ctx2, cancel2 := context.WithTimeout(
		context.Background(), time.Second)
	defer cancel2()

	listRes, err := client.ListStudents(
		ctx2, &pb.Empty{})
	if err != nil {
		log.Fatalf("ListStudents error: %v", err)
	}

	log.Printf("\n=== ListStudents ===")

	for _, s := range listRes.Student {
		log.Printf("ID:%d | %s | %s | %s",
			s.Id, s.Name, s.Email, s.Phone)
	}
}
