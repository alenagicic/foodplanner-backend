package main

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	// Ensure this import path is correct for your models
	"main/main/model"
)

// --- GLOBAL STATE FOR SEQUENTIAL TESTS (State passed between t.Run steps) ---
var (
	globalToken    string
	globalUserID   string
	globalRecipeID string
)

// --- TEST DATA ---
const (
	testUsername    = "e2e_test_user_seq"
	testPassword    = "TestPassword123"
	testRecipeTitle = "E2E Test Recipe"
)

func marshalModel(t *testing.T, data interface{}) string {
	t.Helper()
	bodyBytes, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("Failed to marshal model data: %v", err)
	}
	return string(bodyBytes)
}

func executeAndAssert(t *testing.T, ctx context.Context, req events.APIGatewayProxyRequest, expectedStatus int) events.APIGatewayProxyResponse {
	t.Helper()

	// 1. Execute the handler
	resp, err := mainHandler(ctx, req)
	if err != nil {
		t.Fatalf("mainHandler returned an unexpected error: %v", err)
	}

	// 2. Assert Status Code
	if resp.StatusCode != expectedStatus {
		t.Errorf("Handler for %s %s returned wrong status code: got %v, want %v. Body: %s",
			req.HTTPMethod, req.Path, resp.StatusCode, expectedStatus, resp.Body)
		// Fail the test step immediately on critical failure
		t.FailNow()
	}
	return resp
}

func TestE2E_FullApplicationFlow(t *testing.T) {
	ctx := context.Background()

	// 1. AUTH FLOW: SIGNUP & SIGNIN
	t.Run("AuthFlow", func(t *testing.T) {
		t.Run("1_Signup", func(t *testing.T) {
			// A. Prepare Payload
			authData := model.AuthModel{Username: testUsername, Password: testPassword}
			reqBody := marshalModel(t, authData)

			// B. Prepare Request
			req := events.APIGatewayProxyRequest{
				Path:       "/auth/signup",
				HTTPMethod: "POST",
				Body:       reqBody,
				Headers:    map[string]string{"Content-Type": "application/json"},
			}

			// C. Execute and Assert (Assuming 200 OK or 201 Created)
			resp := executeAndAssert(t, ctx, req, 200)

			// D. Extract Token & UserID
			var responseData map[string]interface{}
			if err := json.Unmarshal([]byte(resp.Body), &responseData); err != nil {
				t.Fatalf("Failed to unmarshal signup response: %v", err)
			}
			// Store global state for next tests
			globalToken = responseData["token"].(string)
			globalUserID = responseData["id"].(string)
		})

		t.Run("2_Signin", func(t *testing.T) {
			if globalToken == "" {
				t.Skip("Skipping: Signup failed.")
			}

			// A. Prepare Payload
			authData := model.AuthModel{Username: testUsername, Password: testPassword}
			reqBody := marshalModel(t, authData)

			// B. Prepare Request
			req := events.APIGatewayProxyRequest{
				Path:       "/auth/signin",
				HTTPMethod: "POST",
				Body:       reqBody,
				Headers:    map[string]string{"Content-Type": "application/json"},
			}

			// C. Execute and Assert (Assuming 200 OK)
			executeAndAssert(t, ctx, req, 200)
		})
	})

	// 2. USER CRUD FLOW
	t.Run("UserFlow", func(t *testing.T) {
		if globalToken == "" || globalUserID == "" {
			t.Skip("Skipping UserFlow: Auth failed.")
		}

		t.Run("3_PutUser", func(t *testing.T) {
			// A. Prepare Payload (Update)
			userData := model.UserModel{
				Id:       globalUserID,
				Username: testUsername,
				Password: "NewSecurePassword123",
			}
			reqBody := marshalModel(t, userData)

			// B. Prepare Request
			req := events.APIGatewayProxyRequest{
				Path:       "/user",
				HTTPMethod: "PUT",
				Body:       reqBody,
				Headers: map[string]string{
					"Content-Type":  "application/json",
					"Authorization": fmt.Sprintf("Bearer %s", globalToken),
				},
			}
			// C. Execute and Assert (Assuming 200 OK for update)
			executeAndAssert(t, ctx, req, 200)
		})

		t.Run("4_GetUser", func(t *testing.T) {
			// A. Prepare Request
			req := events.APIGatewayProxyRequest{
				Path:       fmt.Sprintf("/user/%s", globalUserID),
				HTTPMethod: "GET",
				Headers: map[string]string{
					"Authorization": fmt.Sprintf("Bearer %s", globalToken),
				},
			}
			// B. Execute and Assert (Assuming 200 OK)
			executeAndAssert(t, ctx, req, 200)
		})

		t.Run("5_DeleteUser", func(t *testing.T) {
			// A. Prepare Request
			req := events.APIGatewayProxyRequest{
				Path:       fmt.Sprintf("/user/%s", globalUserID),
				HTTPMethod: "DELETE",
				Headers: map[string]string{
					"Authorization": fmt.Sprintf("Bearer %s", globalToken),
				},
			}
			// B. Execute and Assert (Assuming 204 No Content)
			executeAndAssert(t, ctx, req, 204)

			// C. Final check: ensure user is truly deleted (expect 404 Not Found)
			req.HTTPMethod = "GET"
			executeAndAssert(t, ctx, req, 404)
		})
	})

	// 3. RECIPE CRUD FLOW (Requires fresh signin as user was deleted, but we'll reuse the token if possible)
	t.Run("RecipeFlow", func(t *testing.T) {
		if globalToken == "" {
			t.Skip("Skipping RecipeFlow: Auth failed.")
		}

		t.Run("6_PostRecipe", func(t *testing.T) {
			// A. Prepare Payload
			recipeData := model.RecipeModel{
				Title:       testRecipeTitle,
				Description: "A test recipe description",
				Content:     "Test content.",
				Tag:         map[string]string{"difficulty": "easy"},
				Image:       map[string]string{"url": "test.jpg"},
			}
			reqBody := marshalModel(t, recipeData)

			// B. Prepare Request
			req := events.APIGatewayProxyRequest{
				Path:       "/recipe",
				HTTPMethod: "POST",
				Body:       reqBody,
				Headers: map[string]string{
					"Content-Type":  "application/json",
					"Authorization": fmt.Sprintf("Bearer %s", globalToken),
				},
			}

			// C. Execute and Assert
			resp := executeAndAssert(t, ctx, req, 201) // Assuming 201 Created

			// D. Extract Recipe ID
			var responseData model.RecipeModel
			json.Unmarshal([]byte(resp.Body), &responseData)
			globalRecipeID = responseData.Id
		})

		t.Run("7_GetRecipe", func(t *testing.T) {
			if globalRecipeID == "" {
				t.Skip("Skipping: Recipe POST failed.")
			}

			// A. Prepare Request
			req := events.APIGatewayProxyRequest{
				Path:       fmt.Sprintf("/recipe/%s", globalRecipeID),
				HTTPMethod: "GET",
				Headers: map[string]string{
					"Authorization": fmt.Sprintf("Bearer %s", globalToken),
				},
			}
			// B. Execute and Assert (Assuming 200 OK)
			executeAndAssert(t, ctx, req, 200)
		})

		t.Run("8_PutRecipe", func(t *testing.T) {
			if globalRecipeID == "" {
				t.Skip("Skipping: Recipe POST failed.")
			}

			// A. Prepare Payload (Update title)
			recipeData := model.RecipeModel{
				Id:          globalRecipeID,
				Title:       "Updated Test Recipe Title",
				Description: "Updated description.",
				Content:     "Updated content.",
				Tag:         map[string]string{"difficulty": "hard"},
				Image:       map[string]string{"url": "updated.jpg"},
			}
			reqBody := marshalModel(t, recipeData)

			// B. Prepare Request
			req := events.APIGatewayProxyRequest{
				Path:       "/recipe",
				HTTPMethod: "PUT",
				Body:       reqBody,
				Headers: map[string]string{
					"Content-Type":  "application/json",
					"Authorization": fmt.Sprintf("Bearer %s", globalToken),
				},
			}
			// C. Execute and Assert (Assuming 200 OK)
			executeAndAssert(t, ctx, req, 200)
		})

		t.Run("9_DeleteRecipe", func(t *testing.T) {
			if globalRecipeID == "" {
				t.Skip("Skipping: Recipe POST failed.")
			}

			// A. Prepare Request
			req := events.APIGatewayProxyRequest{
				Path:       fmt.Sprintf("/recipe/%s", globalRecipeID),
				HTTPMethod: "DELETE",
				Headers: map[string]string{
					"Authorization": fmt.Sprintf("Bearer %s", globalToken),
				},
			}
			// B. Execute and Assert (Assuming 204 No Content)
			executeAndAssert(t, ctx, req, 204)

			// C. Final check: ensure recipe is truly deleted (expect 404 Not Found)
			req.HTTPMethod = "GET"
			executeAndAssert(t, ctx, req, 404)
		})
	})
}
