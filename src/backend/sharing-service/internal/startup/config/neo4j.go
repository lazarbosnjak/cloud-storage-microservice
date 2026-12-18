package config

type neo4J struct {
	DatabaseURI string
	Username    string
	Password    string
}

func loadNeo4JConfig() neo4J {
	return neo4J{
		DatabaseURI: getString("NEO4J_DB_URI"),
		Username:    getString("NEO4J_USER"),
		Password:    getString("NEO4J_PASS"),
	}
}
