package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Program struct {
    ID          primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    Name        string             `json:"name"`
    Description string             `json:"description"`
    Duration    string             `json:"duration"`
}

type Department struct {
    ID   primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    Name string             `json:"name"`
    HOD  string             `json:"hod"`
}

type Admission struct {
    ID     primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    Name   string             `json:"name"`
    Email  string             `json:"email"`
    Course string             `json:"course"`
}

type Contact struct {
    ID      primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    Name    string             `json:"name"`
    Email   string             `json:"email"`
    Message string             `json:"message"`
}
