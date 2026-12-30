package mongodb

import (
	"context"
	"fmt"
	"gin_template/pkg/logger"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestMain(m *testing.M) {
	logger.InitLogger(false)
	m.Run()
}

func TestConn(t *testing.T) {
	mdb := NewMongoDBTool(MongodbConf{
		Url:       "127.0.0.1:27017",
		Username:  "test",
		Password:  "test",
		DefaultDB: "test",
	})
	fmt.Printf("%+v\n", mdb)
	err := mdb.Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		err := mdb.Close()
		if err != nil {
			t.Fatal(err)
		}
	}()
	count, err := mdb.DB.Collection("test").CountDocuments(context.Background(), bson.M{})
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(count)
}

func TestMultiConn(t *testing.T) {
	mdb1 := NewMongoDBTool(MongodbConf{
		Url:       "127.0.0.1:27017",
		Username:  "test",
		Password:  "test",
		DefaultDB: "test",
	})
	mdb2 := NewMongoDBTool(MongodbConf{
		Url:       "127.0.0.1:27017",
		Username:  "test2",
		Password:  "test2",
		DefaultDB: "test2",
	})
	fmt.Printf("%+v\n", mdb1)
	fmt.Printf("%+v\n", mdb2)
	err := mdb1.Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		err := mdb1.Close()
		if err != nil {
			t.Fatal(err)
		}
	}()
	err = mdb2.Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		err := mdb2.Close()
		if err != nil {
			t.Fatal(err)
		}
	}()

	count, err := mdb1.DB.Collection("test").CountDocuments(context.Background(), bson.M{})
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(count)
	count, err = mdb2.DB.Collection("test").CountDocuments(context.Background(), bson.M{})
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(count)

}
