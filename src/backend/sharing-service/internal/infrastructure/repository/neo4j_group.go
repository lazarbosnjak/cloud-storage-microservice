package repository

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"sharing-service/internal/domain/model"

	"github.com/neo4j/neo4j-go-driver/v6/neo4j"
)

const dbName = "neo4j"

func (c *Neo4JClient) CreateGroup(
	ctx context.Context,
	group *model.Group,
) error {
	session := c.driver.NewSession(ctx, neo4j.SessionConfig{
		DatabaseName: dbName,
	})
	defer func() {
		if err := session.Close(ctx); err != nil {
			slog.Error("neo4j session close", "err", err)
		}
	}()

	_, err := session.ExecuteWrite(ctx,
		func(tx neo4j.ManagedTransaction) (any, error) {
			params := make(map[string]any)
			var memberCypher strings.Builder
			for i, member := range group.Members {
				memberID := fmt.Sprintf("memberId%d", i)
				memberName := fmt.Sprintf("memberName%d", i)
				fmt.Fprintf(
					&memberCypher,
					"\nMERGE (member%d :User {id: $%s, name: $%s})-[:MEMBER_OF]->(group)\n",
					i, memberID, memberName)

				params[memberID] = member.ID
				params[memberName] = member.Name
			}

			cypher := `
			MERGE (owner :User {id: $ownerId, name: $ownerName})
			MERGE (group :Group {id: randomUUID(), name: $groupName})

			MERGE (owner)-[:OWNS]->(group)
			`
			cypher += memberCypher.String()

			params["ownerId"] = group.Owner.ID
			params["ownerName"] = group.Owner.Name
			params["groupName"] = group.Name

			_, err := tx.Run(ctx, cypher, params)
			if err != nil {
				return nil, fmt.Errorf("CreateUser managed transaction: %w", err)
			}

			return nil, nil
		},
	)
	if err != nil {
		return err
	}

	return nil
}
