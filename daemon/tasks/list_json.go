package tasks

import (
	"context"
	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	pb "github.com/besrabasant/ssh-tunnel-manager/rpc"
)

func ListConfigurationsJSONTask(ctx context.Context, _ *pb.ListConfigurationsJSONRequest, app application.TunnelApplication) (*pb.ListConfigurationsJSONResponse, error) {
	cfgs, err := app.ListProfiles(ctx)
	if err != nil {
		return nil, err
	}
	if len(cfgs) == 0 {
		return &pb.ListConfigurationsJSONResponse{Configs: []*pb.TunnelConfig{}}, nil
	}

	resp := &pb.ListConfigurationsJSONResponse{Configs: make([]*pb.TunnelConfig, 0, len(cfgs))}
	for _, profile := range cfgs {
		resp.Configs = append(resp.Configs, profileToRPC(profile))
	}

	return resp, nil
}
