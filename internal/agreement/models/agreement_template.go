package models

import (
	_ "embed"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	AgreementTemplateCollection = "agreement_templates"
	DefaultAgreementTemplateKey = "default"
)

type AgreementTemplate struct {
	Signature string              `bson:"signature" json:"signature"`
	ID        primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	Key       string              `bson:"key" json:"key"`
	Header    string              `bson:"header" json:"header"`
	Body      string              `bson:"body" json:"body"`
	Footer    string              `bson:"footer" json:"footer"`
	UpdatedBy *primitive.ObjectID `bson:"updatedBy,omitempty" json:"updatedBy,omitempty"`
	CreatedAt time.Time           `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time           `bson:"updatedAt" json:"updatedAt"`
}

// DefaultBody is the body-only template for new installations.
//
//go:embed body.html
var DefaultBody string
