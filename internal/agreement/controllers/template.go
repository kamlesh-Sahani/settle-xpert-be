package controllers

import (
	"log"
	"strings"
	"time"

	"lead-crm/backend/database"
	"lead-crm/backend/internal/agreement/models"
	"lead-crm/backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/kamlesh-Sahani/go-commons/response"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type UpdateAgreementTemplateRequest struct {
	Signature *string `json:"signature"`
	Header    *string `json:"header"`
	Body      *string `json:"body"`
	Footer    *string `json:"footer"`
}

// GetTemplate returns the stored agreement header, body, and footer templates.
func GetTemplate(c *gin.Context) {
	tpl, err := readTemplate(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, "Failed to fetch agreement template")
		return
	}

	response.Success(c, "Agreement template fetched successfully", gin.H{
		"signature": tpl.Signature,
		"header":    tpl.Header,
		"body":      tpl.Body,
		"footer":    tpl.Footer,
	})
}

// UpdateTemplate updates the agreement header, body, footer, or any combination in the database.
func UpdateTemplate(c *gin.Context) {
	emp, ok := utils.GetAuthEmployee(c)
	if !ok || emp == nil {
		response.Unauthorized(c, "Unauthorized")
		return
	}
	updatedByID, err := primitive.ObjectIDFromHex(strings.TrimSpace(emp.EmployeeID))
	if err != nil || updatedByID.IsZero() {
		response.Unauthorized(c, "Invalid authenticated employee")
		return
	}

	var req UpdateAgreementTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}
	if req.Header == nil && req.Body == nil && req.Footer == nil && req.Signature == nil {
		response.BadRequest(c, "Provide a template section or signature")
		return
	}

	if req.Signature != nil {
		if _, err := signatureImage(*req.Signature); err != nil {
			response.BadRequest(c, err.Error())
			return
		}
	}
	now := time.Now().UTC()
	setFields := bson.M{
		"updatedBy": &updatedByID,
		"updatedAt": now,
	}
	setOnInsert := bson.M{
		"key":       models.DefaultAgreementTemplateKey,
		"createdAt": now,
	}

	if req.Signature != nil {
		setFields["signature"] = *req.Signature
	}
	if req.Header != nil {
		setFields["header"] = *req.Header
	} else {
		setOnInsert["header"] = ""
	}

	if req.Body != nil {
		if strings.TrimSpace(stripHTMLTags(*req.Body)) == "" {
			response.BadRequest(c, "Agreement body cannot be empty")
			return
		}
		setFields["body"] = *req.Body
	} else {
		setOnInsert["body"] = models.DefaultBody
	}

	if req.Footer != nil {
		setFields["footer"] = *req.Footer
	} else {
		setOnInsert["footer"] = ""
	}

	col := database.GetCollection(models.AgreementTemplateCollection)
	if col == nil {
		response.InternalServerError(c, "Database service unavailable")
		return
	}
	ctx := c.Request.Context()
	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var updated models.AgreementTemplate
	err = col.FindOneAndUpdate(
		ctx,
		bson.M{"key": models.DefaultAgreementTemplateKey},
		bson.M{
			"$set":         setFields,
			"$setOnInsert": setOnInsert,
		},
		opts,
	).Decode(&updated)
	if err != nil {
		log.Printf("[ERROR] [AgreementUpdateTemplate] FindOneAndUpdate failed: %v", err)
		response.InternalServerError(c, "Failed to update agreement template")
		return
	}

	response.Success(c, "Agreement template updated successfully", nil)
}
