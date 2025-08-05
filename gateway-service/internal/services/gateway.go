package services

import (
	"context"
	"github.com/iamdmitryvolkov0/microservices/pb"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
)

type GatewayService struct {
	logger     zerolog.Logger
	taskClient pb.TaskServiceClient
}

func NewGatewayService(logger zerolog.Logger, grpcConn *grpc.ClientConn) *GatewayService {
	return &GatewayService{
		logger:     logger,
		taskClient: pb.NewTaskServiceClient(grpcConn),
	}
}

func (s *GatewayService) CreateTask(ctx context.Context, title, content string) (string, error) {
	resp, err := s.taskClient.CreateTask(ctx, &pb.CreateTaskRequest{
		Title:   title,
		Content: content,
	})
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to create task")
		return "", err
	}
	s.logger.Info().Str("id", resp.Id).Str("title", title).Msg("Task created")
	return resp.Id, nil
}

func (s *GatewayService) ListTasks(ctx context.Context) ([]*pb.Task, error) {
	resp, err := s.taskClient.ListTasks(ctx, &pb.ListTasksRequest{})
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to list tasks")
		return nil, err
	}
	s.logger.Info().Int("count", len(resp.Tasks)).Msg("Tasks listed")
	return resp.Tasks, nil
}

func (s *GatewayService) DeleteTask(ctx context.Context, id string) error {
	_, err := s.taskClient.DeleteTask(ctx, &pb.DeleteTaskRequest{Id: id})
	if err != nil {
		s.logger.Error().Err(err).Str("id", id).Msg("Failed to delete task")
		return err
	}
	s.logger.Info().Str("id", id).Msg("Task deleted")
	return nil
}

func (s *GatewayService) DoneTask(ctx context.Context, id string) error {
	_, err := s.taskClient.DoneTask(ctx, &pb.DoneTaskRequest{Id: id})
	if err != nil {
		s.logger.Error().Err(err).Str("id", id).Msg("Failed to mark task as done")
		return err
	}
	s.logger.Info().Str("id", id).Msg("Task marked as done")
	return nil
}
