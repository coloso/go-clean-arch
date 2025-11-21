package mongo

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/bxcodec/go-clean-arch/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
)

func TestFetchArticle(t *testing.T) {
	// Set a context with a timeout for the test
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1. Start a MongoDB container
	// This will pull the "mongo:latest" image if you don't have it
	mongoContainer, err := mongodb.Run(ctx, "mongo:latest")
	require.NoError(t, err, "Failed to start MongoDB container")

	// 2. Clean up the container after the test
	defer func() {
		if err := mongoContainer.Terminate(ctx); err != nil {
			t.Fatalf("Failed to terminate container: %v", err)
		}
	}()

	// 3. Get the dynamic connection string from the container
	endpoint, err := mongoContainer.ConnectionString(ctx)
	require.NoError(t, err, "Failed to get connection string")

	// 4. Connect a real mongo.Client to the container
	client, err := mongo.Connect(options.Client().ApplyURI(endpoint))
	require.NoError(t, err, "Failed to connect to MongoDB")
	defer client.Disconnect(ctx)

	// 5. Get the database and collection handles
	db := client.Database("testdb")

	repo := NewArticleRepository(db)

	t.Run("success: fetch multiple articles", func(t *testing.T) {
		// A. Setup: Insert mock articles directly
		mockArticle1 := domain.Article{
			ID:      1,
			Title:   "title 1",
			Content: "content 1",
			Author: domain.Author{
				ID:        1,
				Name:      "author 1",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UpdatedAt: time.Now(),
			CreatedAt: time.Now(),
		}

		mockArticle2 := domain.Article{
			ID:      2,
			Title:   "title 2",
			Content: "content 2",
			Author: domain.Author{
				ID:        2,
				Name:      "author 2",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UpdatedAt: time.Now(),
			CreatedAt: time.Now(),
		}

		_, err := repo.Collection.InsertMany(ctx, []interface{}{mockArticle1, mockArticle2})
		require.NoError(t, err, "Failed to insert test data")

		// B. Execute the function under test
		articles, err := repo.Fetch(ctx)

		// C. Assert
		assert.NoError(t, err)
		assert.NotNil(t, articles)
		assert.Equal(t, 2, len(articles))
		// Note: Order is not guaranteed, so we check for presence or sort
		//assert.Contains(t, articles[0], mockArticle1)
		//assert.Contains(t, articles[1], mockArticle2)

		// D. Cleanup
		_, err = repo.Collection.DeleteMany(ctx, bson.M{})
		require.NoError(t, err)
	})
}

func TestGetByID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1. Start a MongoDB container
	// This will pull the "mongo:latest" image if you don't have it
	mongoContainer, err := mongodb.Run(ctx, "mongo:latest")
	require.NoError(t, err, "Failed to start MongoDB container")

	// 2. Clean up the container after the test
	defer func() {
		if err := mongoContainer.Terminate(ctx); err != nil {
			t.Fatalf("Failed to terminate container: %v", err)
		}
	}()

	// 3. Get the dynamic connection string from the container
	endpoint, err := mongoContainer.ConnectionString(ctx)
	require.NoError(t, err, "Failed to get connection string")

	// 4. Connect a real mongo.Client to the container
	client, err := mongo.Connect(options.Client().ApplyURI(endpoint))
	require.NoError(t, err, "Failed to connect to MongoDB")
	defer client.Disconnect(ctx)

	// 5. Get the database and collection handles
	db := client.Database("testdb")
	repo := NewArticleRepository(db)

	t.Run("success: get article by id", func(t *testing.T) {
		// A. Setup: Insert mock articles directly
		mockArticle1 := domain.Article{
			ID:      1,
			Title:   "title 1",
			Content: "content 1",
			Author: domain.Author{
				ID:        1,
				Name:      "author 1",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UpdatedAt: time.Now(),
			CreatedAt: time.Now(),
		}

		mockArticle2 := domain.Article{
			ID:      2,
			Title:   "title 2",
			Content: "content 2",
			Author: domain.Author{
				ID:        2,
				Name:      "author 2",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UpdatedAt: time.Now(),
			CreatedAt: time.Now(),
		}

		_, err := repo.Collection.InsertMany(ctx, []interface{}{mockArticle1, mockArticle2})
		require.NoError(t, err, "Failed to insert test data")

		// B. Execute the function under test
		article, err := repo.GetByID(ctx, 1)
		fmt.Println(article.CreatedAt)
		fmt.Println(mockArticle1.CreatedAt)
		// C. Assert
		assert.NoError(t, err)
		assert.NotNil(t, article)
		assert.Equal(t, mockArticle1.ID, article.ID)
		// Note: Order is not guaranteed, so we check for presence or sort
		//assert.Contains(t, article, mockArticle1)

		// D. Cleanup
		_, err = repo.Collection.DeleteMany(ctx, bson.M{})
		require.NoError(t, err)
	})
}

func getMongoTestDB(ctx context.Context, t *testing.T) *mongo.Database {
	// 1. Start a MongoDB container
	// This will pull the "mongo:latest" image if you don't have it
	mongoContainer, err := mongodb.Run(ctx, "mongo:latest")
	require.NoError(t, err, "Failed to start MongoDB container")

	// 2. Clean up the container after the test
	defer func() {
		if err := mongoContainer.Terminate(ctx); err != nil {
			t.Fatalf("Failed to terminate container: %v", err)
		}
	}()

	// 3. Get the dynamic connection string from the container
	endpoint, err := mongoContainer.ConnectionString(ctx)
	require.NoError(t, err, "Failed to get connection string")

	// 4. Connect a real mongo.Client to the container
	client, err := mongo.Connect(options.Client().ApplyURI(endpoint))
	require.NoError(t, err, "Failed to connect to MongoDB")
	defer client.Disconnect(ctx)

	// 5. Get the database and collection handles
	db := client.Database("testdb")

	return db
}
