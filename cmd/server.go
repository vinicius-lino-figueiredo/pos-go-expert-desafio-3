package main

import (
	"database/sql"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	_ "github.com/mattn/go-sqlite3"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/graph"
	"github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/db"
	rest "github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/handler"
	"github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/pb"
	"github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/service"
	"google.golang.org/grpc"
)

const defaultPort = "8080"

func main() {
	log.Println("starting")
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	log.Println("running http on port", port)

	log.Println("starting sqlite3")
	conn, err := sql.Open("sqlite3", "./db.sqlite")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	q := db.New(conn)

	log.Println("creating graphql resolver")

	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{Q: q}}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	log.Println("creating http handler")

	r := rest.NewHandler(q)

	http.Handle("/rest/", http.StripPrefix("/rest", r))

	http.Handle("/graphql", playground.Handler("GraphQL playground", "/graphql/query"))
	http.Handle("/graphql/query", srv)

	log.Printf("connect to http://localhost:%s/graphql for GraphQL playground", port)
	go func() {
		log.Fatal(http.ListenAndServe(":"+port, nil))
	}()

	log.Println("creating grpc service")

	s := service.NewOrderService(q)

	grpcServer := grpc.NewServer()

	pb.RegisterOrderServiceServer(grpcServer, s)

	lis, err := net.Listen("tcp", ":8000")
	if err != nil {
		log.Fatal(err)
	}

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}

}
