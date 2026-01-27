// internal/etcd/client.go
package etcd

import (
	"context"
	"log"

	clientv3 "go.etcd.io/etcd/client/v3"
)

var Client *clientv3.Client

func Init() {
	c, err := clientv3.New(clientv3.Config{
		Endpoints: []string{"etcd:2379"},
	})
	if err != nil {
		panic(err)
	}
	Client = c
}

func HasPermission(key string) bool {
	resp, err := Client.Get(context.Background(), key)
	if err != nil {
		log.Println("etcd error:", err)
		return false
	}
	return len(resp.Kvs) > 0
}
