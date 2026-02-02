package service

import (
	"context"
	"errors"
	"time"

	pb "github.com/Eferigho/go-scheduler/api/proto/scheduler"
	"github.com/Eferigho/go-scheduler/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AppointmentRepository is the interface for storing and querying appointments.
type AppointmentRepository interface {
	Create(ctx context.Context, apt *Appointment) error
	GetByID(ctx context.Context, id string) (*Appointment, error)
	List(ctx context.Context, userID string, fromTime, toTime int64) ([]*Appointment, error)
	Delete(ctx context.Context, id string) error
	HasOverlap(ctx context.Context, startTime, endTime int64, excludeID string) (bool, error)
	Ping(ctx context.Context) error
}

// Appointment is the domain model.
type Appointment struct {
	ID          string
	Title       string
	Description string
	StartTime   int64
	EndTime     int64
	UserID      string
	CreatedAt   int64
	UpdatedAt   int64
}

// AppointmentService implements pb.SchedulerServiceServer.
type AppointmentService struct {
	pb.UnimplementedSchedulerServiceServer
	repo AppointmentRepository
}

// NewAppointmentService wires up the service with its repository.
func NewAppointmentService(repo AppointmentRepository) *AppointmentService {
	return &AppointmentService{repo: repo}
}

const maxRetries = 3

// CreateAppointment books a new slot. Checks for overlaps and retries on serialization failures.
func (s *AppointmentService) CreateAppointment(ctx context.Context, req *pb.CreateAppointmentRequest) (*pb.CreateAppointmentResponse, error) {
	if err := validateCreateRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	now := time.Now().Unix()
	apt := &Appointment{
		Title:       req.Title,
		Description: req.Description,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		UserID:      req.UserId,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		lastErr = s.repo.Create(ctx, apt)
		if lastErr == nil {
			return &pb.CreateAppointmentResponse{
				Appointment: appointmentToProto(apt),
			}, nil
		}
		if errors.Is(lastErr, repository.ErrConflict) {
			return nil, status.Error(codes.AlreadyExists, "This time slot overlaps with an existing appointment. Please choose a different time.")
		}
		if !repository.IsSerializationFailure(lastErr) {
			return nil, status.Errorf(codes.Internal, "create appointment: %v", lastErr)
		}
		// Back off and retry when Postgres reports a serialization conflict
		if attempt < maxRetries-1 {
			time.Sleep(time.Duration(attempt+1) * 50 * time.Millisecond)
		}
	}
	return nil, status.Error(codes.Aborted, "Too many people booking at once—please try again in a moment.")
}

// GetAppointment fetches one appointment by ID.
func (s *AppointmentService) GetAppointment(ctx context.Context, req *pb.GetAppointmentRequest) (*pb.GetAppointmentResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "Please provide an appointment ID")
	}

	apt, err := s.repo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get appointment: %v", err)
	}
	if apt == nil {
		return nil, status.Error(codes.NotFound, "We couldn't find that appointment.")
	}
	return &pb.GetAppointmentResponse{Appointment: appointmentToProto(apt)}, nil
}

// ListAppointments lists appointments with optional filters.
func (s *AppointmentService) ListAppointments(ctx context.Context, req *pb.ListAppointmentsRequest) (*pb.ListAppointmentsResponse, error) {
	appointments, err := s.repo.List(ctx, req.UserId, req.FromTime, req.ToTime)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list appointments: %v", err)
	}

	protos := make([]*pb.Appointment, len(appointments))
	for i, apt := range appointments {
		protos[i] = appointmentToProto(apt)
	}
	return &pb.ListAppointmentsResponse{Appointments: protos}, nil
}

// DeleteAppointment removes an appointment.
func (s *AppointmentService) DeleteAppointment(ctx context.Context, req *pb.DeleteAppointmentRequest) (*pb.DeleteAppointmentResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "Please provide an appointment ID")
	}

	if err := s.repo.Delete(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "delete appointment: %v", err)
	}
	return &pb.DeleteAppointmentResponse{}, nil
}

// Check pings the database to verify we're healthy.
func (s *AppointmentService) Check(ctx context.Context, req *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	if s.repo == nil {
		return &pb.HealthCheckResponse{Ok: false}, nil
	}
	if err := s.repo.Ping(ctx); err != nil {
		return &pb.HealthCheckResponse{Ok: false}, nil
	}
	return &pb.HealthCheckResponse{Ok: true}, nil
}

func validateCreateRequest(req *pb.CreateAppointmentRequest) error {
	if req.Title == "" {
		return errors.New("Please add a title")
	}
	if req.StartTime <= 0 {
		return errors.New("Please set a start time")
	}
	if req.EndTime <= 0 {
		return errors.New("Please set an end time")
	}
	if req.EndTime <= req.StartTime {
		return errors.New("End time should be after start time")
	}
	if req.UserId == "" {
		return errors.New("Please provide a user ID")
	}
	return nil
}

func appointmentToProto(apt *Appointment) *pb.Appointment {
	if apt == nil {
		return nil
	}
	return &pb.Appointment{
		Id:          apt.ID,
		Title:       apt.Title,
		Description: apt.Description,
		StartTime:   apt.StartTime,
		EndTime:     apt.EndTime,
		UserId:      apt.UserID,
		CreatedAt:   apt.CreatedAt,
		UpdatedAt:   apt.UpdatedAt,
	}
}
