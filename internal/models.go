package internal

import (
	internal "domain-checker/internal/enums"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TaskModel struct
type TaskModel struct {
	ID        primitive.ObjectID  `json:"_id,omitempty" bson:"_id,omitempty"`
	UID       string              `json:"uid,omitempty" bson:"uid,omitempty"`
	TLD       string              `json:"tld,omitempty" bson:"tld,omitempty"`
	Type      int                 `json:"type,omitempty" bson:"type,omitempty"`
	TLDTime   int64               `json:"tldTime,omitempty" bson:"tldTime,omitempty"`
	NotifyAt  int64               `json:"notifyAt,omitempty" bson:"notifyAt,omitempty"`
	Done      bool                `json:"done,omitempty" bson:"done,omitempty"`
	CreatedAt primitive.Timestamp `json:"createdAt,omitempty" bson:"createdAt,omitempty"`
	UpdatedAt primitive.Timestamp `json:"updatedAt,omitempty" bson:"updatedAt,omitempty"`
}

// TaskType returns taskType string
func (t *TaskModel) TaskType() string {
	return internal.TaskTypes[t.Type]
}

// Save saves to db if not exists or updates existing document with current data
func (t *TaskModel) Save() (string, error) {
	ctx, _ := CreateCTX(15)
	collection := DB.Collection("tasks")
	result := collection.FindOne(ctx, bson.M{"_id": t.ID})

	var foundTask TaskModel
	decodeErr := result.Decode(&foundTask)

	// Task found, update task
	if decodeErr == nil {
		doc, err := bson.Marshal(t)

		if err != nil {
			return "", err
		}

		ctx, _ := CreateCTX(15)
		_, err = collection.ReplaceOne(ctx, bson.M{"_id": t.ID}, doc)

		if err != nil {
			return "", err
		}

		return "updated", nil
	}

	// create new if does task was NOT found
	doc, err := bson.Marshal(t)

	if err != nil {
		return "", err
	}

	ctx, _ = CreateCTX(15)
	_, err = collection.InsertOne(ctx, doc)

	if err != nil {
		return "", err
	}

	return "created", nil
}

// RemoveTask removes task
func RemoveTask(taskID primitive.ObjectID, userID string) (bool, error) {
	collection := DB.Collection("tasks")
	ctx, _ := CreateCTX(15)
	_, err := collection.DeleteOne(ctx, bson.M{"_id": taskID, "uid": userID})

	if err != nil {
		return false, err
	}

	return true, nil
}

// FindTask finds by top level domain and user id
func FindTask(userID string, tld string) (TaskModel, error) {
	collection := DB.Collection("tasks")
	ctx, _ := CreateCTX(15)

	result := collection.FindOne(ctx, bson.M{"uid": userID, "tld": tld})

	var task TaskModel
	err := result.Decode(&task)

	if err != nil {
		return TaskModel{}, errors.New("not_found")
	}

	return task, nil
}
