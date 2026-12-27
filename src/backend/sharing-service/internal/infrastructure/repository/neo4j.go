package repository

import (
	"context"
	"fmt"
	"log/slog"

	"sharing-service/internal/startup/config"

	"github.com/neo4j/neo4j-go-driver/v6/neo4j"
)

type Neo4JClient struct {
	driver neo4j.Driver
}

func NewNeo4JClient(ctx context.Context, cfg *config.Config) (*Neo4JClient, error) {
	uri := cfg.Neo4J.DatabaseURI
	user := cfg.Neo4J.Username
	pass := cfg.Neo4J.Password

	auth := neo4j.BasicAuth(user, pass, "")

	driver, err := neo4j.NewDriver(uri, auth)
	if err != nil {
		return nil, err
	}

	client := &Neo4JClient{
		driver: driver,
	}

	if err := client.CheckConnection(ctx); err != nil {
		return nil, err
	}

	return client, nil
}

func (c *Neo4JClient) CheckConnection(ctx context.Context) error {
	err := c.driver.VerifyConnectivity(ctx)
	if err != nil {
		slog.Error("neo4j verify connection", "err", err)
		return fmt.Errorf("neo4j verify connection: %w", err)
	}

	slog.Info(`Neo4J connection verified`, "server address", c.driver.Target().Host)

	return nil
}

func (c *Neo4JClient) CloseDriverConn(ctx context.Context) error {
	if err := c.driver.Close(ctx); err != nil {
		slog.Error("neo4j driver close connection", "err", err)
		return fmt.Errorf("neo4j driver close connection: %w", err)
	}

	return nil
}

func closeSession(ctx context.Context, session neo4j.Session) {
}
