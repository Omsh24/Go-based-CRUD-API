package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/Omsh24/mongodbapi/model"
	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// data that should be in .env
const connectionString = "mongodb+srv://omshukla:12344321@cluster0.s5cwylt.mongodb.net/?appName=Cluster0"
const dbName = "netflix"
const colName = "watchlist"

// MOST IMPORTANT
var collection *mongo.Collection

// connect with mongodb
// init func runs only one time at the start
func init() {
	// client options
	clientOptions := options.Client().ApplyURI(connectionString)

	// connect to mongodb
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("MongoDB connection Success")

	collection = client.Database(dbName).Collection(colName)

	// if collection instance is ready
	fmt.Println("Connection instance is ready")
}

// mongodb helps

// insert 1 record
func insertOneMovie(movie model.Netflix) {
	inserted, err := collection.InsertOne(context.Background(), movie)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted one movie into the DB with ID:", inserted.InsertedID)
	fmt.Println(inserted)
}

// update 1 record
func updateOneMovie(movieId string) {
	// converts string id to acceptable id in DB
	id, _ := primitive.ObjectIDFromHex(movieId)
	// filtering to find the one with this id (remember id is stored as _id)
	filter := bson.M{"_id": id}
	// what we are going to update into the object
	update := bson.M{"$set": bson.M{"watched": true}}

	// applying the changes
	result, err := collection.UpdateOne(context.Background(), filter, update)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Modified Count: ", result.ModifiedCount)
}

// deletion of a record
func deleteOneMovie(movieId string) {
	id, _ := primitive.ObjectIDFromHex(movieId)
	filter := bson.M{"_id": id}

	deleteCnt, err := collection.DeleteOne(context.Background(), filter)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Movie got deleted", deleteCnt.DeletedCount)
}

// delete all record
func deleteAllMovie() int64 {
	// filter := bson.M{{}}		// empty parenthesis represent that select all
	deleteCnt, err := collection.DeleteMany(context.Background(), bson.D{{}}, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Movie got deleted", deleteCnt.DeletedCount)
	return deleteCnt.DeletedCount
}

// // get all collections
// func getAllMovies() []primitive.M {
// 	// this means we are trying to find all (bson.M{}) from the collection
// 	cur, err := collection.Find(context.Background(), bson.M{})
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	// cur (or cursor) is a large iterable object that contains alot of data, we can iterate through
// 	// it using .Next (kinda like a Linked list)
// 	var movies []primitive.M

// 	for cur.Next(context.Background()) {
// 		var movie bson.M
// 		err := cur.Decode(movie)
// 		if err != nil {
// 			log.Fatal(err)
// 		}
// 		movies = append(movies, movie)
// 	}

// 	defer cur.Close(context.Background())
// 	return movies
// }
func getAllMovies() []primitive.M {
    ctx := context.Background()

    cur, err := collection.Find(ctx, bson.M{})
    if err != nil {
        log.Fatal(err)
    }
    defer cur.Close(ctx)

    var movies []primitive.M
    for cur.Next(ctx) {
        var movie bson.M
        if err := cur.Decode(&movie); err != nil { // <-- pass pointer
            log.Fatal("cursor decode error:", err)
        }
        movies = append(movies, movie)
    }

    if err := cur.Err(); err != nil {
        log.Fatal("cursor iteration error:", err)
    }

    return movies
}


// Actual controllers that we will be sending to routes folder
// func GetMyAllMovies(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
// 	allMovies := getAllMovies()
// 	json.NewEncoder(w).Encode(allMovies)
// }
func GetMyAllMovies(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    allMovies := getAllMovies()
    json.NewEncoder(w).Encode(allMovies)
}


func CreateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
	w.Header().Set("Allow-Control-Allow-Methods", "POST")

	var movie model.Netflix
	_ = json.NewDecoder(r.Body).Decode(&movie)
	insertOneMovie(movie)

	json.NewEncoder(w).Encode(movie)
}

func MarkedAsWatched(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
	w.Header().Set("Allow-Control-Allow-Methods", "PUT")

	params := mux.Vars(r) // Now params will have key value pairs
	updateOneMovie(params["id"])

	response := "Marked the movie as watched with id " + params["id"]
	json.NewEncoder(w).Encode(response)
}

func DeleteAMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
	w.Header().Set("Allow-Control-Allow-Methods", "DELETE")

	params := mux.Vars(r) // Now params will have key value pairs
	deleteOneMovie(params["id"])

	response := "Deleted the movie with id " + params["id"]
	json.NewEncoder(w).Encode(response)
}

func DeleteAllMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
	w.Header().Set("Allow-Control-Allow-Methods", "DELETE")

	cnt := deleteAllMovie()

	json.NewEncoder(w).Encode(cnt)
}
