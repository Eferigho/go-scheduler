package service

import (
	"context"
	"errors"
	"testing"

	pb "github.com/Eferigho/go-scheduler/api/proto/scheduler"
	"github.com/Eferigho/go-scheduler/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// mockRepo implements AppointmentRepository for testing.
type mockRepo struct {
	createErr   error
	getByID     *Appointment
	getByIDErr  error
	list        []*Appointment
	listErr     error
	deleteErr   error
	hasOverlap  bool
	hasOverlapErr error
	pingErr     error
}

func (m *mockRepo) Create(ctx context.Context, apt *Appointment) error { return m.createErr }
func (m *mockRepo) GetByID(ctx context.Context, id string) (*Appointment, error) {
	return m.getByID, m.getByIDErr
}
func (m *mockRepo) List(ctx context.Context, userID string, fromTime, toTime int64) ([]*Appointment, error) {
	return m.list, m.listErr
}
func (m *mockRepo) Delete(ctx context.Context, id string) error { return m.deleteErr }
func (m *mockRepo) HasOverlap(ctx context.Context, startTime, endTime int64, excludeID string) (bool, error) {
	return m.hasOverlap, m.hasOverlapErr
}
func (m *mockRepo) Ping(ctx context.Context) error { return m.pingErr }

func TestCreateAppointment_Validation(t *testing.T) {
	svc := NewAppointmentService(&mockRepo{createErr: errors.New("should not be called")})
	ctx := context.Background()

	tests := []struct {
		name string
		req  *pb.CreateAppointmentRequest
		want codes.Code
	}{
		{"missing title", &pb.CreateAppointmentRequest{UserId: "u1", StartTime: 1000, EndTime: 2000}, codes.InvalidArgument},
		{"missing user_id", &pb.CreateAppointmentRequest{Title: "t", StartTime: 1000, EndTime: 2000}, codes.InvalidArgument},
		{"end before start", &pb.CreateAppointmentRequest{Title: "t", UserId: "u1", StartTime: 2000, EndTime: 1000}, codes.InvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CreateAppointment(ctx, tt.req)
			if err == nil {
				t.Fatal("expected error")
			}
			st, ok := status.FromError(err)
			if !ok || st.Code() != tt.want {
				t.Errorf("got code %v, want %v", st.Code(), tt.want)
			}
		})
	}
}

func TestCreateAppointment_Conflict(t *testing.T) {
	svc := NewAppointmentService(&mockRepo{createErr: repository.ErrConflict})
	ctx := context.Background()

	req := &pb.CreateAppointmentRequest{
		Title: "Meeting", UserId: "u1",
		StartTime: 1000, EndTime: 2000,
	}
	_, err := svc.CreateAppointment(ctx, req)
	if err == nil {
		t.Fatal("expected conflict error")
	}
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.AlreadyExists {
		t.Errorf("got code %v, want AlreadyExists", st.Code())
	}
}

func TestGetAppointment_NotFound(t *testing.T) {
	svc := NewAppointmentService(&mockRepo{getByID: nil})
	ctx := context.Background()

	_, err := svc.GetAppointment(ctx, &pb.GetAppointmentRequest{Id: "nonexistent"})
	if err == nil {
		t.Fatal("expected not found")
	}
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.NotFound {
		t.Errorf("got code %v, want NotFound", st.Code())
	}
}

func TestCheck_Healthy(t *testing.T) {
	svc := NewAppointmentService(&mockRepo{})
	ctx := context.Background()

	resp, err := svc.Check(ctx, &pb.HealthCheckRequest{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !resp.Ok {
		t.Error("expected ok=true")
	}
}
