package configs

import (
	"os"

	"github.com/gocql/gocql"
)

var Session *gocql.Session

func Init() error {
	var err error
	cluster := gocql.NewCluster("127.0.0.1")
	cluster.Keyspace = os.Getenv("DB_KEYSPACE")
	cluster.Consistency = gocql.Quorum
	Session, err = cluster.CreateSession()
	if err != nil {
		return err
	}
	return nil
}
