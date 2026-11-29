package controllers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestSanitizeLeadFilter_WithoutAssignPermissionScopesToEmployee(t *testing.T) {
	currentEmpID := primitive.NewObjectID()
	otherEmpID := primitive.NewObjectID()

	rawFilter := bson.M{
		"status":      "NEW",
		"assigned_to": otherEmpID.Hex(),
		"$and": []bson.M{
			{"assigned_to": otherEmpID.Hex()},
			{"personal.city": "Mumbai"},
		},
	}

	got := sanitizeLeadFilter(rawFilter, false, currentEmpID, nil)

	if got["assigned_to"] != currentEmpID {
		t.Fatalf("expected assigned_to %v, got %v", currentEmpID, got["assigned_to"])
	}
	if got["status"] != "NEW" {
		t.Fatalf("expected status NEW, got %v", got["status"])
	}
	andClauses, ok := got["$and"].([]bson.M)
	if !ok || len(andClauses) != 1 || andClauses[0]["personal.city"] != "Mumbai" {
		t.Fatalf("expected client assigned_to stripped from $and and city kept, got %v", got["$and"])
	}
	if _, ok := got["deleted_at"]; !ok {
		t.Fatalf("expected deleted_at soft-delete filter to be set")
	}
}

func TestSanitizeLeadFilter_WithAssignPermissionAllowsAllAndAssignedFilter(t *testing.T) {
	targetEmpID := primitive.NewObjectID()

	gotAll := sanitizeLeadFilter(bson.M{"status": "NEW"}, true, primitive.NilObjectID, nil)
	if _, exists := gotAll["assigned_to"]; exists {
		t.Fatalf("did not expect assigned_to filter when not requested by user with assign permission")
	}

	gotFiltered := sanitizeLeadFilter(bson.M{"assigned_to": targetEmpID.Hex()}, true, primitive.NilObjectID, nil)
	if gotFiltered["assigned_to"] != targetEmpID {
		t.Fatalf("expected assigned_to coerced to %v, got %v", targetEmpID, gotFiltered["assigned_to"])
	}

	empNames := map[string]string{
		targetEmpID.Hex(): "Kamlesh Sahani",
	}
	gotRegex := sanitizeLeadFilter(
		bson.M{"assigned_to": primitive.Regex{Pattern: "kamlesh", Options: "i"}},
		true,
		primitive.NilObjectID,
		empNames,
	)
	inClause, ok := gotRegex["assigned_to"].(bson.M)
	if !ok {
		t.Fatalf("expected bson.M $in clause for regex assigned_to, got %T", gotRegex["assigned_to"])
	}
	inSlice, ok := inClause["$in"].([]any)
	if !ok || len(inSlice) != 1 || inSlice[0] != targetEmpID {
		t.Fatalf("expected $in [%v], got %v", targetEmpID, inClause["$in"])
	}
}

func TestList_WithoutAssignPermissionAndMissingEmployeeReturnsUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/lead/list", strings.NewReader(`{"page":1,"limit":10}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("permissions", []string{"lead:read"})

	List(c)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d (%s)", rec.Code, rec.Body.String())
	}
}
