package repositories

import (
	"context"
	"fmt"
	"testing"

	"base/testutils"
)

func TestUserRepository_Create(t *testing.T) {
	testDB := testutils.SetupTestDB(t)
	defer testDB.TeardownTestDB(t)
	testDB.CleanupTables(t)

	repo := NewUserRepository(testDB.DB)
	ctx := context.Background()

	user := testutils.CreateTestUser("test@example.com", "Test User")

	err := repo.Create(ctx, user)
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, user.ID)
}

func TestUserRepository_GetByID(t *testing.T) {
	testDB := testutils.SetupTestDB(t)
	defer testDB.TeardownTestDB(t)
	testDB.CleanupTables(t)

	repo := NewUserRepository(testDB.DB)
	ctx := context.Background()


	user := testutils.CreateTestUser("test@example.com", "Test User")
	err := repo.Create(ctx, user)
	testutils.AssertNoError(t, err)


	retrieved, err := repo.GetByID(ctx, user.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, retrieved)
	testutils.AssertEqual(t, user.Email, retrieved.Email)
	testutils.AssertEqual(t, user.Name, retrieved.Name)
}

func TestUserRepository_GetByEmail(t *testing.T) {
	testDB := testutils.SetupTestDB(t)
	defer testDB.TeardownTestDB(t)
	testDB.CleanupTables(t)

	repo := NewUserRepository(testDB.DB)
	ctx := context.Background()


	user := testutils.CreateTestUser("test@example.com", "Test User")
	err := repo.Create(ctx, user)
	testutils.AssertNoError(t, err)


	retrieved, err := repo.GetByEmail(ctx, "test@example.com")
	testutils.AssertNoError(t, err)
	testutils.AssertNotNil(t, retrieved)
	testutils.AssertEqual(t, user.ID, retrieved.ID)
}

func TestUserRepository_GetByEmail_NotFound(t *testing.T) {
	testDB := testutils.SetupTestDB(t)
	defer testDB.TeardownTestDB(t)
	testDB.CleanupTables(t)

	repo := NewUserRepository(testDB.DB)
	ctx := context.Background()


	retrieved, err := repo.GetByEmail(ctx, "nonexistent@example.com")
	testutils.AssertNoError(t, err)

	if retrieved != nil {
		t.Fatal("Expected nil for non-existent user")
	}
}

func TestUserRepository_Update(t *testing.T) {
	testDB := testutils.SetupTestDB(t)
	defer testDB.TeardownTestDB(t)
	testDB.CleanupTables(t)

	repo := NewUserRepository(testDB.DB)
	ctx := context.Background()


	user := testutils.CreateTestUser("test@example.com", "Test User")
	err := repo.Create(ctx, user)
	testutils.AssertNoError(t, err)


	user.Name = "Updated Name"
	user.Phone = "+9876543210"
	err = repo.Update(ctx, user)
	testutils.AssertNoError(t, err)


	retrieved, err := repo.GetByID(ctx, user.ID)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, "Updated Name", retrieved.Name)
	testutils.AssertEqual(t, "+9876543210", retrieved.Phone)
}

func TestUserRepository_Delete(t *testing.T) {
	testDB := testutils.SetupTestDB(t)
	defer testDB.TeardownTestDB(t)
	testDB.CleanupTables(t)

	repo := NewUserRepository(testDB.DB)
	ctx := context.Background()


	user := testutils.CreateTestUser("test@example.com", "Test User")
	err := repo.Create(ctx, user)
	testutils.AssertNoError(t, err)


	err = repo.Delete(ctx, user.ID)
	testutils.AssertNoError(t, err)


	_, err = repo.GetByID(ctx, user.ID)
	testutils.AssertError(t, err)
}

func TestUserRepository_List(t *testing.T) {
	testDB := testutils.SetupTestDB(t)
	if testDB == nil {
		return
	}
	defer testDB.TeardownTestDB(t)

	repo := NewUserRepository(testDB.DB)
	ctx := context.Background()


	for i := 0; i < 5; i++ {
		user := testutils.CreateTestUser(fmt.Sprintf("test%d@example.com", i), "Test User")
		err := repo.Create(ctx, user)
		testutils.AssertNoError(t, err)
	}


	users, total, err := repo.List(ctx, 10, 0)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, 5, total)
	testutils.AssertEqual(t, 5, len(users))
}
