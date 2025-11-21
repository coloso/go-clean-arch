package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/bxcodec/go-clean-arch/domain"
	"github.com/labstack/gommon/log"
)

type AuditRepository struct {
	Collection *mongo.Collection
}

func NewAuditRepository(db *mongo.Database) *AuditRepository {
	return &AuditRepository{Collection: db.Collection("audits")}
}

func (r *AuditRepository) Store(ctx context.Context, audit domain.Audit) error {
	insertOneResult, err := r.Collection.InsertOne(ctx, audit)
	if err != nil {
		log.Error("Insert failed: ", err)
	}
	log.Info("Inserted document with _id:", insertOneResult.InsertedID)
	return nil
}
