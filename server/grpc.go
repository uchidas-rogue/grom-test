package main

import (
	"log"
	"net"
	"os"

	"github.com/uchidas-rogue/grom-test/server/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"
)

type grpcServer struct {
	address  string
	globalDB *service.GlobalDB
	shardDB  *service.ShardingDB
}

func NewGRPCServer(address string) *grpcServer {
	return &grpcServer{
		address: address,
	}
}

func (s *grpcServer) Run() error {

	// 証明書と秘密鍵の読み込み
	creds, err := credentials.NewServerTLSFromFile("creds/server.crt", "creds/server.key")
	if err != nil {
		log.Fatalf("failed to load TLS keys: %v", err)
	}

	gRPCServer := grpc.NewServer(grpc.Creds(creds))

	// ここでサービスを登録する
	if os.Getenv("DEVELOPMENT") == "true" {
		reflection.Register(gRPCServer)
	}
	logger := service.NewLogger()

	// グローバルDBの初期化
	s.globalDB = service.NewGlobalDB(logger)
	// shardingDBの初期化
	s.shardDB = service.NewShardingDB(logger)

	// UserInitServiceの初期化とテストデータの挿入
	userInitService := service.NewUserInitService(s.shardDB)
	if err := userInitService.InitUsers(); err != nil {
		log.Fatalf("failed to initialize users: %v", err)
	}

	// サーバーの起動
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	log.Println("Starting gRPC server on", s.address)
	return gRPCServer.Serve(listener)
}
