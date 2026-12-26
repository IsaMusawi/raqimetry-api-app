package grpcclient

import (
	"context"

	"raqimetry-app/internal/config"
	authv1 "raqimetry-app/proto/auth/v1"
	imagev1 "raqimetry-app/proto/image/v1"

	"go.uber.org/fx"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Clients struct {
	AuthConn  *grpc.ClientConn
	ImageConn *grpc.ClientConn
	Auth      authv1.AuthServiceClient
	Image     imagev1.ImageServiceClient
}

func NewClients(lc fx.Lifecycle, cfg *config.Config, log *zap.SugaredLogger) (*Clients, error) {
	authConn, err := grpc.NewClient(
		cfg.AuthGRPCAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	imageConn, err := grpc.NewClient(
		cfg.ImageGRPCAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		_ = authConn.Close()
		return nil, err
	}

	clients := &Clients{
		AuthConn:  authConn,
		ImageConn: imageConn,
		Auth:      authv1.NewAuthServiceClient(authConn),
		Image:     imagev1.NewImageServiceClient(imageConn),
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Infow("gRPC client siap", "auth", cfg.AuthGRPCAddr, "image", cfg.ImageGRPCAddr)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("menutup koneksi gRPC client...")
			_ = authConn.Close()
			_ = imageConn.Close()
			return nil
		},
	})

	return clients, nil
}

var Module = fx.Module("grpcclient", fx.Provide(NewClients))