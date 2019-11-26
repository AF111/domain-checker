package internal

import (
	internal "domain-checker/internal/enums"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// TaskModel struct
type TaskModel struct {
	ID       primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	UID      string             `json:"uid,omitempty" bson:"uid,omitempty"`
	TLD      string             `json:"tld,omitempty" bson:"tld,omitempty"`
	Type     int                `json:"type,omitempty" bson:"type,omitempty"`
	NotifyAt int64              `json:"notifyAt,omitempty" bson:"notifyAt,omitempty"`
}

// TaskType returns taskType string
func (t *TaskModel) TaskType() string {
	return internal.TaskTypes[t.Type]
}

// Save saves to db
func (t *TaskModel) Save() (bool, error) {
	collection := DB.Collection("tasks")
	result := collection.FindOne(DBCtx, bson.M{"_id": t.ID})

	// Update if exists
	if result != nil {
		doc, err := bson.Marshal(t)

		if err != nil {
			return false, err
		}

		collection.FindOneAndUpdate(DBCtx, bson.M{"_id": t.ID}, doc)

		return true, nil
	}

	// create new if does NOT exist
	doc, err := bson.Marshal(t)

	if err != nil {
		return false, err
	}

	_, err = collection.InsertOne(DBCtx, doc)

	if err != nil {
		return false, err
	}

	return true, nil
}

// Remove removes task
func (t *TaskModel) Remove() bool {
	collection := DB.Collection("tasks")
	collection.FindOneAndDelete(DBCtx, bson.M{"_id": t.ID})

	return true
}

// FindTaskByTLD fetches task from db
func FindTaskByTLD(tld string) *mongo.SingleResult {
	collection := DB.Collection("tasks")

	result := collection.FindOne(DBCtx, bson.M{"tld": tld})
	return result
}
