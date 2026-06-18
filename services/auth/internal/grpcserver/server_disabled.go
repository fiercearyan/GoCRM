//go:build !grpc

package grpcserver

import "context"

// Start is the no-op gRPC server used when the binary is built without the
// "grpc" tag. It allows the service to run (REST only) without protoc-generated
// stubs. Build with `-tags grpc` after `make proto` to enable real gRPC.
func Start(_ context.Context, d Deps) (StopFunc, error) {
	d.Logger.Info("gRPC server disabled (build with -tags grpc after running make proto)", "addr", d.Addr)
	return func(context.Context) error { return nil }, nil
}
