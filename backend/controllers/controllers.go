package controllers

import (
    "context"
    "encoding/json"
    "net/http"
    "time"
    "uec_backend/config"
    "uec_backend/models"

    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
)

var programCollection *mongo.Collection = config.DB.Collection("programs")
var deptCollection *mongo.Collection = config.DB.Collection("departments")
var admissionCollection *mongo.Collection = config.DB.Collection("admissions")
var contactCollection *mongo.Collection = config.DB.Collection("contacts")

func GetPrograms(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    cursor, err := programCollection.Find(ctx, bson.M{})
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    var programs []models.Program
    if err = cursor.All(ctx, &programs); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(programs)
}

func AddAdmission(w http.ResponseWriter, r *http.Request) {
    var admission models.Admission
    _ = json.NewDecoder(r.Body).Decode(&admission)
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    _, err := admissionCollection.InsertOne(ctx, admission)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(admission)
}

func SaveContact(w http.ResponseWriter, r *http.Request) {
    var contact models.Contact
    _ = json.NewDecoder(r.Body).Decode(&contact)
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    _, err := contactCollection.InsertOne(ctx, contact)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(contact)
}
