package task

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type RepositoryTestSuite struct {
	suite.Suite
	db     *sql.DB
	client *gorm.DB
	mock   sqlmock.Sqlmock
	repo   *repository
}

func TestRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(RepositoryTestSuite))
}

func (suite *RepositoryTestSuite) SetupTest() {
	suite.db, suite.mock, _ = sqlmock.New()
	suite.client, _ = gorm.Open(mysql.New(mysql.Config{
		Conn:                      suite.db,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	suite.repo = &repository{db: suite.client}
}

func (suite *RepositoryTestSuite) TearDownTest() {
	connPool, _ := suite.client.DB()
	connPool.Close()
	suite.db.Close()
}

// TestCreateTask_Success 測試成功建立任務
func (suite *RepositoryTestSuite) TestCreateTask_Success() {
	statusIncomplete := StatusIncomplete
	req := CreateTaskRequest{
		Name:   "Test Task",
		Status: &statusIncomplete,
	}

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec("INSERT INTO `tasks`").
		WithArgs("Test Task", StatusIncomplete).
		WillReturnResult(sqlmock.NewResult(1, 1))
	suite.mock.ExpectCommit()

	result, err := suite.repo.CreateTask(req)

	suite.NoError(err)
	suite.NotNil(result)
	suite.Equal(req.Name, result.Name)
	suite.Equal(*req.Status, result.Status)
	suite.NoError(suite.mock.ExpectationsWereMet())
}

// TestCreateTask_DatabaseError 測試建立任務時資料庫錯誤
func (suite *RepositoryTestSuite) TestCreateTask_DatabaseError() {
	statusIncomplete := StatusIncomplete
	req := CreateTaskRequest{
		Name:   "Test Task",
		Status: &statusIncomplete,
	}

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec("INSERT INTO `tasks` \\((.+)\\) VALUES \\((.+)\\)").
		WillReturnError(errors.New("database error"))
	suite.mock.ExpectRollback()

	result, err := suite.repo.CreateTask(req)

	suite.Error(err)
	suite.Nil(result)
	suite.Equal("database error", err.Error())
	suite.NoError(suite.mock.ExpectationsWereMet())
}

// TestListTask_Success 測試成功取得任務列表
func (suite *RepositoryTestSuite) TestListTask_Success() {
	rows := sqlmock.NewRows([]string{"id", "name", "status"}).
		AddRow(1, "Task 1", StatusIncomplete).
		AddRow(2, "Task 2", StatusCompleted)

	suite.mock.ExpectQuery("SELECT (.+) FROM `tasks`").
		WillReturnRows(rows)

	result := suite.repo.ListTask()

	suite.NotNil(result)
	suite.NoError(suite.mock.ExpectationsWereMet())
}

// TestUpdateTask_Success 測試成功更新任務
func (suite *RepositoryTestSuite) TestUpdateTask_Success() {
	id := 1
	statusCompleted := StatusCompleted
	req := UpdateTaskRequest{
		Name:   "Updated Task",
		Status: &statusCompleted,
	}

	rows := sqlmock.NewRows([]string{"id", "name", "status"}).
		AddRow(id, "Original Task", StatusIncomplete)

	suite.mock.ExpectQuery("SELECT \\* FROM `tasks` WHERE id = \\? ORDER BY `tasks`.`id` LIMIT \\?").
		WithArgs(id, 1).
		WillReturnRows(rows)

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec("UPDATE `tasks` SET `name`=\\?,`status`=\\? WHERE `id` = \\?").
		WithArgs("Updated Task", StatusCompleted, id).
		WillReturnResult(sqlmock.NewResult(0, 1))
	suite.mock.ExpectCommit()

	result, err := suite.repo.UpdateTask(id, req)

	suite.NoError(err)
	suite.NotNil(result)
	suite.NoError(suite.mock.ExpectationsWereMet())
}

// TestUpdateTask_InvalidID 測試更新任務時無效的 ID
func (suite *RepositoryTestSuite) TestUpdateTask_InvalidID() {
	id := 0
	statusCompleted := StatusCompleted
	req := UpdateTaskRequest{
		Name:   "Updated Task",
		Status: &statusCompleted,
	}

	result, err := suite.repo.UpdateTask(id, req)

	suite.Error(err)
	suite.Nil(result)
	suite.Equal(ErrInvalidTaskID, err)
}

// TestUpdateTask_TaskNotFound 測試更新不存在的任務
func (suite *RepositoryTestSuite) TestUpdateTask_TaskNotFound() {
	id := 999
	statusCompleted := StatusCompleted
	req := UpdateTaskRequest{
		Name:   "Updated Task",
		Status: &statusCompleted,
	}

	suite.mock.ExpectQuery("SELECT \\* FROM `tasks` WHERE id = \\? ORDER BY `tasks`.`id` LIMIT \\?").
		WithArgs(id, 1).
		WillReturnError(gorm.ErrRecordNotFound)

	result, err := suite.repo.UpdateTask(id, req)

	suite.Error(err)
	suite.Nil(result)
	suite.Equal(ErrTaskNotFound, err)
	suite.NoError(suite.mock.ExpectationsWereMet())
}

// TestUpdateTask_DatabaseError 測試更新任務時資料庫錯誤
func (suite *RepositoryTestSuite) TestUpdateTask_DatabaseError() {
	id := 1
	statusCompleted := StatusCompleted
	req := UpdateTaskRequest{
		Name:   "Updated Task",
		Status: &statusCompleted,
	}
	dbError := errors.New("database error")

	suite.mock.ExpectQuery("SELECT \\* FROM `tasks` WHERE id = \\? ORDER BY `tasks`.`id` LIMIT \\?").
		WithArgs(id, 1).
		WillReturnError(dbError)

	result, err := suite.repo.UpdateTask(id, req)

	suite.Error(err)
	suite.Nil(result)
	suite.Equal(dbError, err)
	suite.NoError(suite.mock.ExpectationsWereMet())
}

// TestDeleteTaskByID_Success 測試成功刪除任務
func (suite *RepositoryTestSuite) TestDeleteTaskByID_Success() {
	id := 1

	rows := sqlmock.NewRows([]string{"id", "name", "status"}).
		AddRow(id, "Test Task", StatusIncomplete)

	suite.mock.ExpectQuery("SELECT \\* FROM `tasks` WHERE id = \\? ORDER BY `tasks`.`id` LIMIT \\?").
		WithArgs(id, 1).
		WillReturnRows(rows)

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec("DELETE FROM `tasks` WHERE `tasks`.`id` = ?").
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))
	suite.mock.ExpectCommit()

	err := suite.repo.DeleteTaskByID(id)

	suite.NoError(err)
	suite.NoError(suite.mock.ExpectationsWereMet())
}

// TestDeleteTaskByID_TaskNotFound 測試刪除不存在的任務
func (suite *RepositoryTestSuite) TestDeleteTaskByID_TaskNotFound() {
	id := 999

	suite.mock.ExpectQuery("SELECT \\* FROM `tasks` WHERE id = \\? ORDER BY `tasks`.`id` LIMIT \\?").
		WithArgs(id, 1).
		WillReturnError(gorm.ErrRecordNotFound)

	err := suite.repo.DeleteTaskByID(id)

	suite.Error(err)
	suite.Equal(ErrTaskNotFound, err)
	suite.NoError(suite.mock.ExpectationsWereMet())
}

// TestDeleteTaskByID_DatabaseError 測試刪除任務時資料庫錯誤
func (suite *RepositoryTestSuite) TestDeleteTaskByID_DatabaseError() {
	id := 1
	dbError := errors.New("database error")

	suite.mock.ExpectQuery("SELECT \\* FROM `tasks` WHERE id = \\? ORDER BY `tasks`.`id` LIMIT \\?").
		WithArgs(id, 1).
		WillReturnError(dbError)

	err := suite.repo.DeleteTaskByID(id)

	suite.Error(err)
	suite.Equal(dbError, err)
	suite.NoError(suite.mock.ExpectationsWereMet())
}

// TestDeleteTaskByID_DeleteError 測試刪除任務時刪除操作錯誤
func (suite *RepositoryTestSuite) TestDeleteTaskByID_DeleteError() {
	id := 1
	dbError := errors.New("delete error")

	rows := sqlmock.NewRows([]string{"id", "name", "status"}).
		AddRow(id, "Test Task", StatusIncomplete)

	suite.mock.ExpectQuery("SELECT \\* FROM `tasks` WHERE id = \\? ORDER BY `tasks`.`id` LIMIT \\?").
		WithArgs(id, 1).
		WillReturnRows(rows)

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec("DELETE FROM `tasks` WHERE `tasks`.`id` = ?").
		WithArgs(id).
		WillReturnError(dbError)
	suite.mock.ExpectRollback()

	err := suite.repo.DeleteTaskByID(id)

	suite.Error(err)
	suite.Equal(dbError, err)
	suite.NoError(suite.mock.ExpectationsWereMet())
}

// 額外的單元測試
func TestErrorConstants(t *testing.T) {
	suite := new(RepositoryTestSuite)
	suite.SetT(&testing.T{})
	suite.NotNil(ErrTaskNotFound)
	suite.NotNil(ErrInvalidTaskID)
	suite.Equal("task not found", ErrTaskNotFound.Error())
	suite.Equal("task ID is required for update", ErrInvalidTaskID.Error())
}
