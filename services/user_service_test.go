package services

import (
	"context"
	"testing"

	"base/repositories"
	"base/structs"
	"base/testutils"
)

func setupUserServiceTest(t *testing.T) (*testutils.TestDB, UserService) {
	testDB := testutils.SetupTestDB(t)
	if testDB == nil {
		return nil, nil
	}

	userRepo := repositories.NewUserRepository(testDB.DB)
	service := NewUserService(userRepo)

	return testDB, service
}

func TestUserService_CreateUser(t *testing.T) {
	testDB, service := setupUserServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	req := &structs.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
		Phone: "+1234567890",
	}

	user, err := service.CreateUser(ctx, req)
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, user)
	testutils.AssertEqual(t, req.Email, user.Email)
	testutils.AssertEqual(t, req.Name, user.Name)
}

func TestUserService_CreateUser_Duplicate(t *testing.T) {
	testDB, service := setupUserServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()

	req := &structs.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	}


	_, err := service.CreateUser(ctx, req)
	testutils.AssertNoError(t, err)


	_, err = service.CreateUser(ctx, req)
	testutils.AssertError(t, err)
}

func TestUserService_GetUser(t *testing.T) {
	testDB, service := setupUserServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	req := &structs.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	}
	created, err := service.CreateUser(ctx, req)
	testutils.AssertNoError(t, err)


	user, err := service.GetUser(ctx, created.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, user)
	testutils.AssertEqual(t, created.ID, user.ID)
}

func TestUserService_GetOrCreateUserByEmail_Existing(t *testing.T) {
	testDB, service := setupUserServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	req := &structs.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	}
	created, err := service.CreateUser(ctx, req)
	testutils.AssertNoError(t, err)


	user, err := service.GetOrCreateUserByEmail(ctx, "test@example.com", "Different Name")
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, created.ID, user.ID)
	testutils.AssertEqual(t, "Test User", user.Name)
}

func TestUserService_GetOrCreateUserByEmail_New(t *testing.T) {
	testDB, service := setupUserServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	user, err := service.GetOrCreateUserByEmail(ctx, "new@example.com", "New User")
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, user)
	testutils.AssertEqual(t, "new@example.com", user.Email)
	testutils.AssertEqual(t, "New User", user.Name)
}

func TestUserService_UpdateUser(t *testing.T) {
	testDB, service := setupUserServiceTest(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	ctx := context.Background()


	req := &structs.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	}
	created, err := service.CreateUser(ctx, req)
	testutils.AssertNoError(t, err)


	updateReq := &structs.UpdateUserRequest{
		Name:       "Updated Name",
		Phone:      "+9876543210",
		TelegramID: "@testuser",
	}

	updated, err := service.UpdateUser(ctx, created.ID, updateReq)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, "Updated Name", updated.Name)
	testutils.AssertEqual(t, "+9876543210", updated.Phone)
}
