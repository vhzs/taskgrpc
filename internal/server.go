package internal

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/vadim/taskgrpc/proto"
	"github.com/vadim/taskgrpc/internal/storage"
)

var validStatuses = map[string]bool{
	"todo":        true,
	"in_progress": true,
	"done":        true,
}

type Server struct {
	pb.UnimplementedTaskServiceServer
	store *storage.TaskStore
}

func NewServer(store *storage.TaskStore) *Server {
	return &Server{store: store}
}

func (s *Server) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.Task, error) {
	if req.Title == "" {
		return nil, status.Error(codes.InvalidArgument, "title is required")
	}

	task, err := s.store.Create(ctx, req.Title, req.Description)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create: %v", err)
	}

	return taskToProto(task), nil
}

func (s *Server) GetTask(ctx context.Context, req *pb.GetTaskRequest) (*pb.Task, error) {
	task, err := s.store.Get(ctx, req.Id)
	if err == storage.ErrNotFound {
		return nil, status.Error(codes.NotFound, "task not found")
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "db error: %v", err)
	}

	return taskToProto(task), nil
}

func (s *Server) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksResponse, error) {
	if req.Status != "" && !validStatuses[req.Status] {
		return nil, status.Errorf(codes.InvalidArgument, "unknown status %q", req.Status)
	}

	tasks, err := s.store.List(ctx, req.Status)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "db error: %v", err)
	}

	resp := &pb.ListTasksResponse{}
	for _, t := range tasks {
		resp.Tasks = append(resp.Tasks, taskToProto(t))
	}
	return resp, nil
}

func (s *Server) UpdateStatus(ctx context.Context, req *pb.UpdateStatusRequest) (*pb.Task, error) {
	if !validStatuses[req.Status] {
		return nil, status.Errorf(codes.InvalidArgument, "invalid status %q", req.Status)
	}

	task, err := s.store.UpdateStatus(ctx, req.Id, req.Status)
	if err == storage.ErrNotFound {
		return nil, status.Error(codes.NotFound, "task not found")
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "update failed: %v", err)
	}

	return taskToProto(task), nil
}

func (s *Server) DeleteTask(ctx context.Context, req *pb.DeleteTaskRequest) (*pb.Empty, error) {
	err := s.store.Delete(ctx, req.Id)
	if err == storage.ErrNotFound {
		return nil, status.Error(codes.NotFound, "task not found")
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "delete failed: %v", err)
	}
	return &pb.Empty{}, nil
}

func taskToProto(t storage.Task) *pb.Task {
	return &pb.Task{
		Id:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		CreatedAt:   timestamppb.New(t.CreatedAt),
	}
}
