package analysis

import (
	"context"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type mongoRepository struct {
	collection *mongo.Collection
}

func NewMongoRepository(db *mongo.Database, collectionName string) Repository {
	return &mongoRepository{
		collection: db.Collection(collectionName),
	}
}



func (r *mongoRepository) Create(ctx context.Context, result *AnalysisResult) error {
	_, err := r.collection.InsertOne(ctx, result)
	return err
}

func (r *mongoRepository) FindByTarget(ctx context.Context, target string) ([]*AnalysisResult, error) {
	
	var results []*AnalysisResult

	
	findOptions := options.Find().SetSort(bson.D{{Key: "checked_at", Value: -1}})

	
	filter := bson.M{"target": target}

	
	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx) 
	
	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}

func (r *mongoRepository) FindById(ctx context.Context, id uuid.UUID) (*AnalysisResult, error){
	var result AnalysisResult
	filter := bson.M{"_id": id}

	err := r.collection.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		return nil, err
	}
	
	return &result, nil
}