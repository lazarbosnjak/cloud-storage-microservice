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

func (c *Neo4JClient) GetAllGroupsByOwnerID(
	ctx context.Context,
	ownerID string,
) ([]*model.Group, error) {
	session := c.driver.NewSession(ctx, neo4j.SessionConfig{
		DatabaseName: dbName,
	})
	defer func() {
		if err := session.Close(ctx); err != nil {
			slog.Error("neo4j session close", "err", err)
		}
	}()

	groups, err := neo4j.ExecuteRead(ctx, session,
		func(tx neo4j.ManagedTransaction) ([]*model.Group, error) {
			const cypher = `
				MATCH (owner:User {id: $ownerId})-[:OWNS]->(g:Group)
				OPTIONAL MATCH (m:User)-[:MEMBER_OF]->(g)
				RETURN g.id AS id, g.name AS name, owner.id AS ownerId, owner.name AS ownerName,
					collect(m {.id, .name}) AS members
			`
			result, err := tx.Run(ctx, cypher, map[string]any{"ownerId": ownerID})
			if err != nil {
				return nil, err
			}
			records, err := result.Collect(ctx)
			if err != nil {
				return nil, err
			}

			groups := make([]*model.Group, 0, len(records))
			for _, rec := range records {
				g, err := groupFromRecord(rec)
				if err != nil {
					return nil, err
				}
				groups = append(groups, g)
			}
			return groups, nil
		})
	if err != nil {
		return nil, fmt.Errorf("GetAllGroupsByUserId execute read: %w", err)
	}

	return groups, nil
}

func (c *Neo4JClient) GetGroupByID(
	ctx context.Context,
	groupID string,
) (*model.Group, error) {
	session := c.driver.NewSession(ctx, neo4j.SessionConfig{
		DatabaseName: dbName,
	})
	defer func() {
		if err := session.Close(ctx); err != nil {
			slog.Error("neo4j session close", "err", err)
		}
	}()

	group, err := neo4j.ExecuteRead(ctx, session,
		func(tx neo4j.ManagedTransaction) (*model.Group, error) {
			const cypher = `
				MATCH (owner:User)-[:OWNS]->(g:Group {id: $groupId})
				OPTIONAL MATCH (m:User)-[:MEMBER_OF]->(g)
				RETURN g.id AS id, g.name AS name, owner.id AS ownerId, owner.name AS ownerName,
					collect(m {.id, .name}) AS members
			`
			result, err := tx.Run(ctx, cypher, map[string]any{"groupId": groupID})
			if err != nil {
				return nil, err
			}

			if !result.Next(ctx) {
				if err := result.Err(); err != nil {
					return nil, err
				}

				return nil, model.ErrGroupNotFound
			}

			return groupFromRecord(result.Record())
		})
	if err != nil {
		return nil, fmt.Errorf("GetGroupByID execute read: %w", err)
	}

	return group, nil
}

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

func groupFromRecord(rec *neo4j.Record) (*model.Group, error) {
	id, _, err := neo4j.GetRecordValue[string](rec, "id")
	if err != nil {
		return nil, fmt.Errorf("group id: %w", err)
	}
	name, _, err := neo4j.GetRecordValue[string](rec, "name")
	if err != nil {
		return nil, fmt.Errorf("group name: %w", err)
	}
	ownerID, _, err := neo4j.GetRecordValue[string](rec, "ownerId")
	if err != nil {
		return nil, fmt.Errorf("owner id: %w", err)
	}
	ownerName, _, err := neo4j.GetRecordValue[string](rec, "ownerName")
	if err != nil {
		return nil, fmt.Errorf("owner name: %w", err)
	}
	rawMembers, _, err := neo4j.GetRecordValue[[]any](rec, "members")
	if err != nil {
		return nil, fmt.Errorf("members name: %w", err)
	}
	members, err := usersFromMaps(rawMembers)
	if err != nil {
		return nil, fmt.Errorf("group %s: %w", id, err)
	}

	return &model.Group{
		ID:      id,
		Name:    name,
		Owner:   &model.User{ID: ownerID, Name: ownerName},
		Members: members,
	}, nil
}

func usersFromMaps(raw []any) ([]*model.User, error) {
	users := make([]*model.User, 0, len(raw))
	for i, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("member %d: expected map[string]any, got %T", i, item)
		}
		id, ok := m["id"].(string)
		if !ok {
			return nil, fmt.Errorf("member %d: id is %T, expected string", i, m["id"])
		}
		name, ok := m["name"].(string)
		if !ok {
			return nil, fmt.Errorf("member %d: name is %T, expected string", i, m["name"])
		}
		users = append(users, &model.User{ID: id, Name: name})
	}
	return users, nil
}
