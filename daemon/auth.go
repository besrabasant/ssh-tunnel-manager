// SPDX-License-Identifier: MIT
// Version: 1.0.0

package main

import (
	"context"
	"crypto/subtle"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// daemonAuthInterceptor requires the per-user token on every gRPC call.
func daemonAuthInterceptor(token string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		metadataValues, ok := metadata.FromIncomingContext(ctx)
		if !ok || !validDaemonToken(metadataValues.Get("authorization"), token) {
			return nil, status.Error(codes.Unauthenticated, "invalid daemon token")
		}
		return handler(ctx, req)
	}
}

func validDaemonToken(values []string, token string) bool {
	if len(values) != 1 || token == "" {
		return false
	}
	if !strings.HasPrefix(values[0], "Bearer ") {
		return false
	}
	provided := strings.TrimPrefix(values[0], "Bearer ")
	return subtle.ConstantTimeCompare([]byte(provided), []byte(token)) == 1
}
