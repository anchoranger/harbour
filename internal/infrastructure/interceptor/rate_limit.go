package interceptor

import (
	"context"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connectproto"
	"github.com/go-redis/redis_rate/v10"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/peer"
	"google.golang.org/protobuf/types/known/durationpb"
)

func getIP(ctx context.Context) (string, bool) {
	info, ok := connect.CallInfoForServerContext(ctx)
	if !ok {
		return "", false
	}

	if ip := info.RequestHeader().Get("X-Forwarded-For"); ip != "" {
		return ip, true
	}
	if ip := info.RequestHeader().Get("X-Real-IP"); ip != "" {
		return ip, true
	}
	if peerCtx, ok := peer.FromContext(ctx); ok {
		return peerCtx.Addr.String(), true
	}

	return "", false
}

func NewRateLimitInterceptor(rateLimiter *redis_rate.Limiter) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			ip, ok := getIP(ctx)
			if !ok {
				return next(ctx, spec, stream)
			}

			res, err := rateLimiter.Allow(ctx, ip, redis_rate.PerSecond(10))
			if err != nil {
				return err
			}

			if res.Allowed == 0 {
				retryAfter := res.RetryAfter / time.Second

				rateLimitErr := connect.NewError(connect.CodeResourceExhausted, "rate limited: retry later")
				retryInfo := &errdetails.RetryInfo{
					RetryDelay: durationpb.New(retryAfter),
				}
				errorDetail, err := connectproto.NewErrorDetail(retryInfo)
				if err != nil {
					return err
				}
				return rateLimitErr.WithDetail(errorDetail)
			}

			return next(ctx, spec, stream)
		}
	}
}
