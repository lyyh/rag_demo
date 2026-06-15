package auth

import (
	"testing"

	"github.com/google/uuid"

	"rag-demo/backend/internal/domain"
)

func TestCanAccessProjectAllowsAdminAcrossProjects(t *testing.T) {
	claims := &Claims{Role: domain.RoleAdmin}
	if !CanAccessProject(claims, uuid.New()) {
		t.Fatal("admin should access any project")
	}
}

func TestCanAccessProjectRestrictsOperatorToBoundProject(t *testing.T) {
	projectID := uuid.New()
	otherProjectID := uuid.New()
	claims := &Claims{Role: domain.RoleOperator, ProjectID: &projectID}

	if !CanAccessProject(claims, projectID) {
		t.Fatal("operator should access bound project")
	}
	if CanAccessProject(claims, otherProjectID) {
		t.Fatal("operator should not access other projects")
	}
}

func TestPasswordHashRoundTrip(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	if !CheckPassword(hash, "secret") {
		t.Fatal("expected password to match")
	}
	if CheckPassword(hash, "wrong") {
		t.Fatal("expected wrong password to fail")
	}
}
