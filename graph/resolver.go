package graph

import "github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/db"

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	Q *db.Queries
}
