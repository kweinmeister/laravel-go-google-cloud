package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanRegisterAndAreLoggedInWithoutPasswordLeak(t *testing.T) {
	client := tests.New(t)

	res := client.PostJSON("/api/register", map[string]any{
		"name":     "Ada Lovelace",
		"email":    "Ada@Example.COM",
		"password": "Correct-Horse-Battery-Staple-99!",
	}).AssertCreated()

	body := res.JSON[map[string]any]()
	if got, want := body["email"], "ada@example.com"; got != want {
		t.Errorf("response email = %v, want %v", got, want)
	}
	if _, hasPassword := body["password"]; hasPassword {
		t.Error("response unexpectedly included password field")
	}

	idFloat, ok := body["id"].(float64)
	if !ok {
		t.Fatalf("response id type = %T, want float64", body["id"])
	}

	saved, err := model.Find[models.User](client.Context(), int64(idFloat))
	if err != nil {
		t.Fatal(err)
	}
	if saved.Email != "ada@example.com" {
		t.Errorf("saved email = %q, want ada@example.com", saved.Email)
	}

	res.AssertAuthenticatedAs(&saved)
}

func TestRegistrationRejectsDuplicateEmailsCaseInsensitively(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) {
		u.Email = "existing@example.com"
	}))

	client.PostJSON("/api/register", map[string]any{
		"name":     "Duplicate User",
		"email":    "EXISTING@Example.com",
		"password": "Correct-Horse-Battery-Staple-99!",
	}).AssertInvalid("email")
}

func TestRegistrationRejectsWeakPasswords(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", map[string]any{
		"name":     "Weak Password User",
		"email":    "weak@example.com",
		"password": "short",
	}).AssertInvalid("password")
}

func TestRegistrationRejectsOversizedPasswords(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", map[string]any{
		"name":     "Long Password User",
		"email":    "long@example.com",
		"password": strings.Repeat("A", 73),
	}).AssertInvalid("password")
}
