package health

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/cpratham16/khooj/internal/local"
	"github.com/cpratham16/khooj/migrations"
	"github.com/redis/go-redis/v9"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sasl/plain"
)

// Core returns a readiness function for the three required Compose services.
func Core() func(context.Context) []string {
	m := monitor{timeout: 2 * time.Second, ttl: time.Second, checks: []check{
		{"postgres", postgresCheck}, {"redis", redisCheck}, {"kafka", kafkaCheck},
	}}
	return m.unavailable
}

func postgresCheck(ctx context.Context) error {
	password, err := local.Read("secrets", "database_password")
	if err != nil {
		return err
	}
	db, err := migrations.Connect(ctx, "khooj", password)
	if err != nil {
		return err
	}
	defer db.Close(ctx)
	var ok bool
	err = db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.schema_migrations WHERE version=2)
 AND EXISTS (SELECT 1 FROM public.collections WHERE kind='live')`).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("initial migrations missing")
	}
	return nil
}

func redisCheck(ctx context.Context) error {
	password, err := local.Read("secrets", "redis_password")
	if err != nil {
		return err
	}
	client := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:16379", Password: password, MaxRetries: -1, DialerRetries: 1,
		DialTimeout: time.Second, ReadTimeout: time.Second, WriteTimeout: time.Second,
		ContextTimeoutEnabled: true, DisableIdentity: true,
	})
	defer client.Close()
	reply, err := client.Ping(ctx).Result()
	if err != nil {
		return err
	}
	if reply != "PONG" {
		return errors.New("unexpected Redis response")
	}
	return nil
}

const broker = "127.0.0.1:19092"

// Restrict even broker-advertised addresses to the configured local listener.
func dialBroker(ctx context.Context, network, address string) (net.Conn, error) {
	if address != broker {
		return nil, errors.New("unexpected broker")
	}
	d := net.Dialer{Timeout: time.Second}
	return d.DialContext(ctx, "tcp4", broker)
}

func kafkaCheck(ctx context.Context) error {
	password, err := local.Read("secrets", "kafka_password")
	if err != nil {
		return err
	}
	client, err := kgo.NewClient(kgo.SeedBrokers(broker), kgo.Dialer(dialBroker), kgo.RequestRetries(0),
		kgo.SASL(plain.Auth{User: "khooj", Pass: password}.AsMechanism()))
	if err != nil {
		return err
	}
	defer client.Close()
	return client.Ping(ctx)
}
