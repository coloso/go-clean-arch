package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Audit is representing the whole Audit struct
type Audit struct {
	ID         primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	ExamNumber string             `json:"exam_number,omitempty" bson:"exam_number, omitempty"` // 2025-1234567
	Title      string             `json:"title" bson:"title"`
	StartDate  time.Time          `json:"start_date" bson:"start_date"`
	EndDate    time.Time          `json:"end_date" bson:"end_date"`
	Type       string             `json:"type" bson:"type"`       // Revision
	Country    string             `json:"country" bson:"country"` // de, ch, hu
	Status     string             `json:"status" bson:"status"`   // Planning, Examination,
	Catalogues []Catalogue        `json:"catalogues" bson:"catalogues"`
}

type Catalogue struct {
	ID                primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name              string             `json:"name" bson:"name"`
	Type              string             `json:"type" bson:"type"`
	InquiresResponses []InquiryResponse  `json:"inquires_responses" bson:"inquires_responses"`
	Measures          []Measure          `json:"measures" bson:"measures"`
}
type InquiryResponse struct {
	ID       primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Type     string             `json:"type" bson:"type"`       // Yes or No, Dropdown, etc?
	Country  string             `json:"country" bson:"country"` // de, ch, hu
	Inquiry  string             `json:"inquiry" bson:"inquiry"`
	Response string             `json:"response" bson:"response"`
}

type Measure struct {
	ID            primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	MeasureNumber string             `json:"measure_number" bson:"measure_number"` // M00002311
	Title         string             `json:"title" bson:"title"`
	Date          time.Time          `json:"date" bson:"date"`
	Department    string             `json:"department" bson:"department"` // L_DE_3000
	Status        string             `json:"status" bson:"status"`         // closed / open
}

// TODO Images
