// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestIsCanceled(t *testing.T) {
	t.Parallel()

	grpcCanceled := status.Error(codes.Canceled, "context canceled")
	wrappedLikeCLI := fmt.Errorf("error executing with local server: %w",
		fmt.Errorf("harness execution failed: %w",
			fmt.Errorf("gRPC harness streaming failure: %w", grpcCanceled)))

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "context.Canceled", err: context.Canceled, want: true},
		{name: "wrapped context.Canceled", err: fmt.Errorf("local: %w", context.Canceled), want: true},
		{name: "grpc Canceled", err: grpcCanceled, want: true},
		{name: "wrapped grpc Canceled (CLI path)", err: wrappedLikeCLI, want: true},
		{name: "grpc Internal", err: status.Error(codes.Internal, "boom"), want: false},
		{name: "plain error", err: errors.New("nope"), want: false},
		{name: "DeadlineExceeded", err: context.DeadlineExceeded, want: false},
		{name: "grpc DeadlineExceeded", err: status.Error(codes.DeadlineExceeded, "deadline"), want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := isCanceled(tc.err); got != tc.want {
				t.Fatalf("isCanceled(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestIsCanceled_errorsIsMissesWrappedGRPC(t *testing.T) {
	t.Parallel()
	// Documents why isCanceled must check status.Code: the CLI wraps the
	// stream Recv error several times, and errors.Is alone is insufficient.
	err := fmt.Errorf("error executing with local server: %w",
		fmt.Errorf("harness execution failed: %w",
			fmt.Errorf("gRPC harness streaming failure: %w",
				status.Error(codes.Canceled, "context canceled"))))
	if errors.Is(err, context.Canceled) {
		t.Fatal("errors.Is unexpectedly matched; isCanceled status.Code branch may be redundant")
	}
	if !isCanceled(err) {
		t.Fatal("isCanceled should treat wrapped gRPC Canceled as cancellation")
	}
}
