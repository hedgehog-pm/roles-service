package spicedb

import (
	"context"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"google.golang.org/grpc"
)

type client interface {
	WriteRelationships(ctx context.Context, request *v1.WriteRelationshipsRequest, options ...grpc.CallOption) (*v1.WriteRelationshipsResponse, error)
}
