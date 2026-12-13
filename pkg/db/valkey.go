package db

import (
	"bytes"
	"context"
	"encoding/gob"
	"strconv"
	"time"

	"github.com/aws/aws-xray-sdk-go/xray"
	"github.com/valkey-io/valkey-go"
	"go.opentelemetry.io/otel"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/errcode"
)

var tracer = otel.Tracer("github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/db")

type ValkeyClient interface {
	Get(ctx context.Context, key string, dst any) (bool, error)
	Set(ctx context.Context, key string, v any, ttl time.Duration) error
}

type valkeyClient struct {
	client valkey.Client
}

func NewValkeyClient(endpoint string) (ValkeyClient, error) {
	client, err := valkey.NewClient(valkey.ClientOption{
		InitAddress: []string{endpoint},
		// クライアント側のキャッシュは使わない (Valkey サーバー上のキャッシュだけを使う)
		DisableCache: true,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &valkeyClient{
		client: client,
	}, nil
}

func (c *valkeyClient) Get(ctx context.Context, key string, dst any) (bool, error) {
	ctx, seg := xray.BeginSubsegment(ctx, "db.valkeyClient#Get")
	defer seg.Close(nil)

	b, err := c.client.Do(ctx, c.client.B().Get().Key(key).Build()).AsBytes()
	if valkey.IsValkeyNil(err) {
		return false, nil
	}
	if err != nil {
		return false, errcode.New(err)
	}
	err = gob.NewDecoder(bytes.NewBuffer(b)).Decode(dst)
	if err != nil {
		return false, errcode.New(err)
	}
	return true, nil
}

func (c *valkeyClient) Set(ctx context.Context, key string, v any, ttl time.Duration) error {
	ctx, seg := xray.BeginSubsegment(ctx, "db.valkeyClient#Set")
	defer seg.Close(nil)

	buf := new(bytes.Buffer)
	err := gob.NewEncoder(buf).Encode(v)
	if err != nil {
		return errcode.New(err)
	}
	// SET key value PX <ミリ秒>
	cmd := c.client.B().Arbitrary("SET").Keys(key).Args(buf.String(), "PX", strconv.FormatInt(ttl.Milliseconds(), 10)).Build()
	if err := c.client.Do(ctx, cmd).Error(); err != nil {
		return errcode.New(err)
	}
	return nil
}
