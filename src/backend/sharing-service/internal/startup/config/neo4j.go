package config

import configReader "common/config"

type neo4J struct {
	DatabaseURI string
	Username    string
	Password    string
}

func loadNeo4JConfig(conf *configReader.CommonConfigHelper) neo4J {
	return neo4J{
		DatabaseURI: conf.ReadString("NEO4J_DB_URI"),
		Username:    conf.ReadString("NEO4J_USER"),
		Password:    conf.ReadString("NEO4J_PASS"),
	}
}
