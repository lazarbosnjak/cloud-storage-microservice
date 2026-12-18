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

	groupID, err := session.ExecuteWrite(ctx,
		func(tx neo4j.ManagedTransaction) (any, error) {
			params := make(map[string]any)
			var memberCypher strings.Builder
			for i, member := range group.Members {
				memberID := fmt.Sprintf("memberId%d", i)
				memberName := fmt.Sprintf("memberName%d", i)
				fmt.Fprintf(
					&memberCypher,
					"\nMERGE (member%d :User {id: $%s})\nSET member%d.name = $%s\nMERGE (member%d)-[:MEMBER_OF]->(group)\n",
					i, memberID, i, memberName, i)

				params[memberID] = member.ID
				params[memberName] = member.Name
			}

			cypher := `
			MERGE (owner :User {id: $ownerId})
			SET owner.name = $ownerName
			MERGE (group :Group {id: randomUUID(), name: $groupName})

			MERGE (owner)-[:OWNS]->(group)
			`
			cypher += memberCypher.String()
			cypher += "\nRETURN group.id AS id\n"

			params["ownerId"] = group.Owner.ID
			params["ownerName"] = group.Owner.Name
			params["groupName"] = group.Name

			result, err := tx.Run(ctx, cypher, params)
			if err != nil {
				return nil, fmt.Errorf("CreateUser managed transaction: %w", err)
			}

			record, err := result.Single(ctx)
			if err != nil {
				return nil, fmt.Errorf("CreateUser managed transaction: %w", err)
			}

			id, _, err := neo4j.GetRecordValue[string](record, "id")
			if err != nil {
				return nil, fmt.Errorf("CreateUser managed transaction: %w", err)
			}

			return id, nil
		},
	)
	if err != nil {
		return err
	}

	group.ID = groupID.(string)

	return nil
}

func (c *Neo4JClient) UpdateGroup(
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
			memberIDs := make([]any, 0, len(group.Members))
			members := make([]any, 0, len(group.Members))
			for _, member := range group.Members {
				memberIDs = append(memberIDs, member.ID)
				members = append(members, map[string]any{
					"id":   member.ID,
					"name": member.Name,
				})
			}

			cypher := `
			MATCH (:User {id: $ownerId})-[:OWNS]->(group :Group {id: $groupId})
			SET group.name = $groupName

			WITH group
			OPTIONAL MATCH (old :User)-[membership :MEMBER_OF]->(group)
			WHERE NOT old.id IN $memberIds
			DELETE membership

			WITH group, collect(DISTINCT old) AS removed
			FOREACH (user IN [u IN removed WHERE NOT EXISTS { (u)--() }] |
				DELETE user
			)

			WITH group
			FOREACH (member IN $members |
				MERGE (user :User {id: member.id})
				SET user.name = member.name
				MERGE (user)-[:MEMBER_OF]->(group)
			)

			RETURN group.id AS id
			`

			params := map[string]any{
				"ownerId":   group.Owner.ID,
				"groupId":   group.ID,
				"groupName": group.Name,
				"memberIds": memberIDs,
				"members":   members,
			}

			result, err := tx.Run(ctx, cypher, params)
			if err != nil {
				return nil, fmt.Errorf("UpdateGroup managed transaction: %w", err)
			}

			if !result.Next(ctx) {
				if err := result.Err(); err != nil {
					return nil, fmt.Errorf("UpdateGroup managed transaction: %w", err)
				}

				return nil, model.ErrGroupNotFound
			}

			return nil, nil
		},
	)
	if err != nil {
		return err
	}

	return nil
}

func (c *Neo4JClient) DeleteGroup(
	ctx context.Context,
	groupID string,
	ownerID string,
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
			cypher := `
			MATCH (:User {id: $ownerId})-[:OWNS]->(group :Group {id: $groupId})
			OPTIONAL MATCH (user :User)-->(group)
			WITH group, collect(DISTINCT user) AS users
			DETACH DELETE group

			WITH users
			FOREACH (user IN [u IN users WHERE NOT EXISTS { (u)--() }] |
				DELETE user
			)

			RETURN true AS deleted
			`

			params := map[string]any{
				"ownerId": ownerID,
				"groupId": groupID,
			}

			result, err := tx.Run(ctx, cypher, params)
			if err != nil {
				return nil, fmt.Errorf("DeleteGroup managed transaction: %w", err)
			}

			if !result.Next(ctx) {
				if err := result.Err(); err != nil {
					return nil, fmt.Errorf("DeleteGroup managed transaction: %w", err)
				}

				return nil, model.ErrGroupNotFound
			}

			return nil, nil
		},
	)
	if err != nil {
		return err
	}

	return nil
}
