package service

import (
	"session-9/model"
	"session-9/repository"
	"session-9/utils"
	"testing"

	"github.com/stretchr/testify/assert"
)

// func newTestService(initial []model.Student) (*StudentService, *repository.MockStudentRepository) {
// 	repo := &repository.MockStudentRepository{Students: initial}
// 	svc := NewStudentService(repo)
// 	return svc, repo
// }

// func TestStudentService_Create(t *testing.T) {
// 	svc, repo := newTestService([]model.Student{})

// 	created, err := svc.Create(model.Student{
// 		Name: "Budi",
// 		Age:  20,
// 	})
// 	if err != nil {
// 		t.Fatalf("Create returned error: %v", err)
// 	}

// 	if created.ID != 1 {
// 		t.Errorf("expected ID 1, got %d", created.ID)
// 	}
// 	if created.Name != "Budi" {
// 		t.Errorf("expected Name Budi, got %s", created.Name)
// 	}

// 	if len(repo.Students) != 1 {
// 		t.Fatalf("expected repo to have 1 student, got %d", len(repo.Students))
// 	}
// }

// func TestStudentService_GetByID_Found(t *testing.T) {
// 	initial := []model.Student{
// 		{ID: 1, Name: "Andi", Age: 21},
// 		{ID: 2, Name: "Siti", Age: 22},
// 	}
// 	svc, _ := newTestService(initial)

// 	st, err := svc.GetByID(2)
// 	if err != nil {
// 		t.Fatalf("GetByID returned error: %v", err)
// 	}

// 	if st.Name != "Siti" {
// 		t.Errorf("expected Name Siti, got %s", st.Name)
// 	}
// }

// func TestStudentService_GetByID_NotFound(t *testing.T) {
// 	initial := []model.Student{
// 		{ID: 1, Name: "Andi", Age: 21},
// 		{ID: 2, Name: "Siti", Age: 22},
// 	}
// 	svc, _ := newTestService(initial)

// 	_, err := svc.GetByID(999)
// 	if err == nil {
// 		t.Fatalf("expected error, got nil")
// 	}

// 	if err != utils.ErrNotFound {
// 		t.Fatalf("expected ErrNotFound, got %v", err)
// 	}
// }

// func TestStudentService_GetByID_fileError(t *testing.T) {
// 	svc, _ := newTestService([]model.Student{})

// 	_, err := svc.GetByID(1)
// 	if err == nil {
// 		t.Fatalf("expected error, got nil")
// 	}

// 	if err != utils.ErrFile {
// 		t.Fatalf("expected error file, got %v", err)
// 	}
// }

func newTestService() (*StudentService, *repository.MockStudentRepository) {
	mokeRepo := new(repository.MockStudentRepository)
	service := NewStudentService(mokeRepo)
	return service, mokeRepo
}

// func TestStudent_Create(t *testing.T) {
// 	service, repo := newTestService([]model.Student{})

// 	created, err := service.Create(model.Student{
// 		Name: "Rudi",
// 		Age:  20,
// 	})

// 	if err != nil {
// 		t.Fatalf("Created returned error: %v", err)
// 	}

// 	if created.ID != 1 {
// 		t.Errorf("expected ID 1, got %d", created.ID)
// 	}

// 	if created.Name != "Rudi" {
// 		t.Errorf("expected Name Budi, got %s", created.Name)
// 	}

// 	if len(repo.Students) != 1 {
// 		t.Fatalf("expected repo to have 1 student, got %d", len(repo.Students))
// 	}
// }

func TestStudentService_GetByID_Found(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()

	st, err := svc.GetByID(2)
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}

	if st.Name != "Siti" {
		t.Errorf("expected Name Siti, got %s", st.Name)
	}
}

func TestStudentService_GetByID_NotFound(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()

	_, err := svc.GetByID(999)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrNotFound, err)

	repo.AssertExpectations(t)
}

func TestStudentService_GetByID_FileError(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, utils.ErrFile).Once()

	_, err := svc.GetByID(1)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err != utils.ErrFile {
		t.Fatalf("expected error file, got %v", err)
	}
}

// Test GetAll Success
func TestStudentService_GetAll_Success(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()

	students, err := svc.GetAll()

	assert.NoError(t, err)
	assert.Len(t, students, 2)
	assert.Equal(t, "Andi", students[0].Name)
	assert.Equal(t, "Siti", students[1].Name)
	repo.AssertExpectations(t)
}

// Test GetAll Error
func TestStudentService_GetAll_Error(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, utils.ErrFile).Once()

	_, err := svc.GetAll()

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test Create Success with empty list
func TestStudentService_Create_Success_EmptyList(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, nil).Once()
	repo.On("SaveAll", []model.Student{
		{ID: 1, Name: "Budi", Age: 20},
	}).Return(nil).Once()

	created, err := svc.Create(model.Student{
		Name: "Budi",
		Age:  20,
	})

	assert.NoError(t, err)
	assert.Equal(t, 1, created.ID)
	assert.Equal(t, "Budi", created.Name)
	assert.Equal(t, 20, created.Age)
	repo.AssertExpectations(t)
}

// Test Create Success with existing students
func TestStudentService_Create_Success_WithExistingStudents(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 3, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()
	repo.On("SaveAll", []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 3, Name: "Siti", Age: 22},
		{ID: 4, Name: "Budi", Age: 20},
	}).Return(nil).Once()

	created, err := svc.Create(model.Student{
		Name: "Budi",
		Age:  20,
	})

	assert.NoError(t, err)
	assert.Equal(t, 4, created.ID)
	assert.Equal(t, "Budi", created.Name)
	repo.AssertExpectations(t)
}

// Test Create GetAll Error
func TestStudentService_Create_GetAllError(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, utils.ErrFile).Once()

	_, err := svc.Create(model.Student{
		Name: "Budi",
		Age:  20,
	})

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test Create SaveAll Error
func TestStudentService_Create_SaveAllError(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, nil).Once()
	repo.On("SaveAll", []model.Student{
		{ID: 1, Name: "Budi", Age: 20},
	}).Return(utils.ErrFile).Once()

	_, err := svc.Create(model.Student{
		Name: "Budi",
		Age:  20,
	})

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test Update Success
func TestStudentService_Update_Success(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()
	repo.On("SaveAll", []model.Student{
		{ID: 1, Name: "Andi Updated", Age: 25},
		{ID: 2, Name: "Siti", Age: 22},
	}).Return(nil).Once()

	updated, err := svc.Update(1, model.Student{
		Name: "Andi Updated",
		Age:  25,
	})

	assert.NoError(t, err)
	assert.Equal(t, 1, updated.ID)
	assert.Equal(t, "Andi Updated", updated.Name)
	assert.Equal(t, 25, updated.Age)
	repo.AssertExpectations(t)
}

// Test Update Not Found
func TestStudentService_Update_NotFound(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()

	_, err := svc.Update(999, model.Student{
		Name: "Not Exist",
		Age:  99,
	})

	assert.Error(t, err)
	assert.Equal(t, utils.ErrNotFound, err)
	repo.AssertExpectations(t)
}

// Test Update GetAll Error
func TestStudentService_Update_GetAllError(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, utils.ErrFile).Once()

	_, err := svc.Update(1, model.Student{
		Name: "Updated",
		Age:  25,
	})

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test Update SaveAll Error
func TestStudentService_Update_SaveAllError(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()
	repo.On("SaveAll", []model.Student{
		{ID: 1, Name: "Andi Updated", Age: 25},
	}).Return(utils.ErrFile).Once()

	_, err := svc.Update(1, model.Student{
		Name: "Andi Updated",
		Age:  25,
	})

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test Delete Success
func TestStudentService_Delete_Success(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
		{ID: 3, Name: "Budi", Age: 20},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()
	repo.On("SaveAll", []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 3, Name: "Budi", Age: 20},
	}).Return(nil).Once()

	err := svc.Delete(2)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

// Test Delete Not Found
func TestStudentService_Delete_NotFound(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()

	err := svc.Delete(999)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrNotFound, err)
	repo.AssertExpectations(t)
}

// Test Delete GetAll Error
func TestStudentService_Delete_GetAllError(t *testing.T) {
	svc, repo := newTestService()
	repo.On("GetAll").Return([]model.Student{}, utils.ErrFile).Once()

	err := svc.Delete(1)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}

// Test Delete SaveAll Error
func TestStudentService_Delete_SaveAllError(t *testing.T) {
	initial := []model.Student{
		{ID: 1, Name: "Andi", Age: 21},
		{ID: 2, Name: "Siti", Age: 22},
	}
	svc, repo := newTestService()
	repo.On("GetAll").Return(initial, nil).Once()
	repo.On("SaveAll", []model.Student{
		{ID: 2, Name: "Siti", Age: 22},
	}).Return(utils.ErrFile).Once()

	err := svc.Delete(1)

	assert.Error(t, err)
	assert.Equal(t, utils.ErrFile, err)
	repo.AssertExpectations(t)
}
