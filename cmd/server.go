package main

import (
	"database/sql"
	"net"

	_ "github.com/mattn/go-sqlite3"
	"github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/pb"
	"github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/service"
	"google.golang.org/grpc"
)

func main() {

	db, err := sql.Open("sqlite3", "./db.sqlite")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	s := service.NewOrderService(db)

	grpcServer := grpc.NewServer()

	pb.RegisterOrderServiceServer(grpcServer, s)

	lis, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}

	if err := grpcServer.Serve(lis); err != nil {
		panic(err)
	}

}
