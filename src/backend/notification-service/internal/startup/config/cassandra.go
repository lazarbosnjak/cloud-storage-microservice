package config

import configReader "common/config"

type cassandra struct {
	Addr string
}

func newCassandraConfig(conf *configReader.CommonConfigHelper) *cassandra {
	return &cassandra{
		Addr: conf.ReadString("CASSANDRA_ADDR"),
	}
}
