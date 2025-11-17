package ai

import (
	"gitee.com/darkeva/ai-nova/proto"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"oa-rest/config"
)

type ClientPool struct {
	clients chan proto.AIServiceClient
	conns   []*grpc.ClientConn
}

var clientPool *ClientPool

func NewClientPool(target string, poolSize int) (*ClientPool, error) {
	pool := &ClientPool{
		clients: make(chan proto.AIServiceClient, poolSize),
	}

	for i := 0; i < poolSize; i++ {
		conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			// 关闭已创建的连接
			for _, c := range pool.conns {
				c.Close()
			}
			return nil, err
		}

		pool.conns = append(pool.conns, conn)
		pool.clients <- proto.NewAIServiceClient(conn)
	}

	return pool, nil
}

func (p *ClientPool) Get() proto.AIServiceClient {
	return <-p.clients
}

func (p *ClientPool) Put(client proto.AIServiceClient) {
	p.clients <- client
}

func (p *ClientPool) Close() {
	for _, conn := range p.conns {
		conn.Close()
	}
	close(p.clients)
}

func InitClientPool(target string, poolSize int) error {
	log.Warnf("ClientPool init, grpc server: %s", config.AINovaUrl)
	pool, err := NewClientPool(target, poolSize)
	if err != nil {
		log.Fatal(err)
	}
	clientPool = pool
	return nil
}
