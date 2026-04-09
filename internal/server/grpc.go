package server

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/jmaguero/greenstream/gen/sensor"
	"github.com/jmaguero/greenstream/internal/db"
)

// GRPCServer implements the SensorService gRPC interface.
type GRPCServer struct {
	pb.UnimplementedSensorServiceServer
	db *db.DB
}

// New creates a GRPCServer backed by the given DB.
func New(database *db.DB) *GRPCServer {
	return &GRPCServer{db: database}
}

// IngestReading stores a single reading into TimescaleDB.
func (s *GRPCServer) IngestReading(ctx context.Context, req *pb.SensorReading) (*pb.IngestResponse, error) {
	if req.GreenhouseId == "" {
		return nil, status.Error(codes.InvalidArgument, "greenhouse_id is required")
	}
	r := db.Reading{
		Time:         req.Time.AsTime(),
		GreenhouseID: req.GreenhouseId,
		Temperature:  req.Temperature,
		Humidity:     req.Humidity,
		CO2:          req.Co2,
		PARLight:     req.ParLight,
	}
	if err := s.db.InsertReading(ctx, r); err != nil {
		return nil, status.Errorf(codes.Internal, "insert failed: %v", err)
	}
	return &pb.IngestResponse{Ok: true}, nil
}

// StreamReadings polls DB at the requested interval and streams readings to the client.
func (s *GRPCServer) StreamReadings(req *pb.StreamRequest, stream pb.SensorService_StreamReadingsServer) error {
	if req.GreenhouseId == "" {
		return status.Error(codes.InvalidArgument, "greenhouse_id is required")
	}

	interval := time.Duration(req.PollIntervalMs) * time.Millisecond
	if interval <= 0 {
		interval = time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var lastSeen time.Time

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case <-ticker.C:
			readings, err := s.db.QueryAfter(stream.Context(), req.GreenhouseId, lastSeen, 50)
			if err != nil {
				return status.Errorf(codes.Internal, "query failed: %v", err)
			}
			for _, r := range readings {
				if err := stream.Send(toProto(r)); err != nil {
					return err
				}
				if r.Time.After(lastSeen) {
					lastSeen = r.Time
				}
			}
		}
	}
}

func toProto(r db.Reading) *pb.SensorReading {
	return &pb.SensorReading{
		GreenhouseId: r.GreenhouseID,
		Time:         timestamppb.New(r.Time),
		Temperature:  r.Temperature,
		Humidity:     r.Humidity,
		Co2:          r.CO2,
		ParLight:     r.PARLight,
	}
}
