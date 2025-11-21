package mongo

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/bxcodec/go-clean-arch/domain"
	"github.com/labstack/gommon/log"
)

type ArticleRepository struct {
	Collection *mongo.Collection
}

func NewArticleRepository(db *mongo.Database) *ArticleRepository {
	return &ArticleRepository{Collection: db.Collection("articles")}
}

func (r *ArticleRepository) Fetch(ctx context.Context) ([]domain.Article, error) {
	var articles []domain.Article
	cursor, err := r.Collection.Find(ctx, bson.M{})
	if err != nil {
		log.Fatal(err)
		return nil, err
	}
	if err = cursor.All(context.TODO(), &articles); err != nil {
		log.Error(err)
	}

	log.Info("articles found: ", len(articles))
	return articles, nil
}

func (r *ArticleRepository) GetByID(ctx context.Context, id int64) (domain.Article, error) {
	var article domain.Article
	err := r.Collection.FindOne(ctx, bson.M{"_id": id}).Decode(&article)
	if err != nil {
		log.Info("article not found: ", id)
		return article, errors.New("article not found")
	}

	log.Info("article found: ", id)
	return article, nil
}

func (r *ArticleRepository) GetByTitle(ctx context.Context, title string) (domain.Article, error) {
	var article domain.Article
	err := r.Collection.FindOne(ctx, bson.M{"title": title}).Decode(&article)
	if err != nil {
		log.Info("article not found: ", title)
		return article, errors.New("article not found")
	}

	log.Info("article found: ", title)
	return article, nil
}

func (r *ArticleRepository) Store(ctx context.Context, article *domain.Article) error {
	insertOneResult, err := r.Collection.InsertOne(ctx, article)
	if err != nil {
		log.Error("Insert failed: ", err)
	}
	log.Info("Inserted document with _id:", insertOneResult.InsertedID)
	return nil
}

func (r *ArticleRepository) Delete(ctx context.Context, id int64) error {
	deleteResult := r.Collection.FindOneAndDelete(ctx, bson.M{"_id": id})
	if deleteResult.Err() != nil {
		log.Error("delete article failed: ", deleteResult.Err())
		return deleteResult.Err()
	}

	log.Info("article deleted: ", id)
	return nil
}

func (r *ArticleRepository) Update(ctx context.Context, article *domain.Article) {
	// TODO implement me
}
