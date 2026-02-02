package grpcserver

import (
	"context"
	"net"
	"net/http"
	"strings"

	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "github.com/Eferigho/go-scheduler/api/proto/scheduler"
)

// Server runs the gRPC server and the gRPC-Web HTTP bridge for browsers.
type Server struct {
	grpc        *grpc.Server
	svc         pb.SchedulerServiceServer
	addr        string
	grpcWebAddr string
}

// New creates a new gRPC server with interceptors.
func New(svc pb.SchedulerServiceServer, addr string) *Server {
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			recoveryInterceptor,
			loggingInterceptor,
		),
	)
	pb.RegisterSchedulerServiceServer(grpcServer, svc)
	reflection.Register(grpcServer)

	return &Server{
		grpc: grpcServer,
		svc:  svc,
		addr: addr,
	}
}

// SetGRPCWebAddr configures where the gRPC-Web HTTP server listens (for the frontend).
func (s *Server) SetGRPCWebAddr(addr string) {
	s.grpcWebAddr = addr
}

// Serve starts listening and serving gRPC and gRPC-Web requests.
func (s *Server) Serve(ctx context.Context) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	errCh := make(chan error, 2)

	// gRPC server
	go func() {
		errCh <- s.grpc.Serve(lis)
	}()

	// gRPC-Web HTTP server (for browser clients)
	if s.grpcWebAddr != "" {
		wrapped := grpcweb.WrapServer(s.grpc,
			grpcweb.WithOriginFunc(func(origin string) bool {
				// Allow localhost for local dev
				return strings.HasPrefix(origin, "http://localhost:") ||
					strings.HasPrefix(origin, "http://127.0.0.1:") ||
					origin == ""
			}),
		)
		httpServer := &http.Server{
			Addr:    s.grpcWebAddr,
			Handler: wrapped,
		}
		go func() {
			if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				errCh <- err
			}
		}()
		go func() {
			<-ctx.Done()
			_ = httpServer.Shutdown(context.Background())
		}()
	}

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		s.grpc.GracefulStop()
		return ctx.Err()
	}
}
