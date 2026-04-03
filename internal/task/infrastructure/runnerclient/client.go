package runnerclient

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/jacexh/fireman/api/runnerpb"
)

type Client struct {
	conn   *grpc.ClientConn
	runner pb.RunnerServiceClient
}

func Dial(ctx context.Context, addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("dial runner at %s: %w", addr, err)
	}
	return &Client{
		conn:   conn,
		runner: pb.NewRunnerServiceClient(conn),
	}, nil
}

func (c *Client) Session(ctx context.Context) (pb.RunnerService_SessionClient, error) {
	return c.runner.Session(ctx)
}

func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
