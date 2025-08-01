package task

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/suite"
)

type HandlerTestSuite struct {
	suite.Suite
	ctrl     *gomock.Controller
	handler  *Handler
	mockRepo *MockRepository
}

func (suite *HandlerTestSuite) SetupTest() {
	suite.ctrl = gomock.NewController(suite.T())
	suite.mockRepo = NewMockRepository(suite.ctrl)
	suite.handler = &Handler{
		repo:     suite.mockRepo,
		validate: nil,
	}
}

func (suite *HandlerTestSuite) TearDownTest() {
	suite.ctrl.Finish()
}

func setupGinContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	return c, w
}

func (suite *HandlerTestSuite) TestListTask_Success() {
	c, w := setupGinContext()
	c.Request = httptest.NewRequest("GET", "/tasks", nil)

	expectedTasks := []*Task{
		{ID: 1, Name: "Task 1", Status: StatusIncomplete},
		{ID: 2, Name: "Task 2", Status: StatusCompleted},
	}

	suite.mockRepo.EXPECT().ListTask().Return(expectedTasks)

	suite.handler.ListTask(c)

	suite.Equal(http.StatusOK, w.Code)

	var response []*Task
	err := json.Unmarshal(w.Body.Bytes(), &response)
	suite.NoError(err)
	suite.Equal(expectedTasks, response)
}

func (suite *HandlerTestSuite) TestCreateTask_Success() {
	c, w := setupGinContext()

	reqBody := CreateTaskRequest{
		Name:   "New Task",
		Status: &[]Status{StatusIncomplete}[0],
	}
	reqBytes, _ := json.Marshal(reqBody)

	c.Request = httptest.NewRequest("POST", "/tasks", bytes.NewBuffer(reqBytes))
	c.Request.Header.Set("Content-Type", "application/json")

	expectedTask := &Task{
		ID:     1,
		Name:   "New Task",
		Status: StatusIncomplete,
	}

	suite.mockRepo.EXPECT().CreateTask(gomock.Any()).Return(expectedTask, nil)

	suite.handler.CreateTask(c)

	suite.Equal(http.StatusCreated, w.Code)

	var response Task
	err := json.Unmarshal(w.Body.Bytes(), &response)
	suite.NoError(err)
	suite.Equal(expectedTask, &response)
}

func (suite *HandlerTestSuite) TestCreateTask_InvalidRequestBody() {
	c, w := setupGinContext()

	invalidJSON := `{"name": "Task", "status": "invalid"}`
	c.Request = httptest.NewRequest("POST", "/tasks", bytes.NewBufferString(invalidJSON))
	c.Request.Header.Set("Content-Type", "application/json")

	suite.handler.CreateTask(c)

	suite.Equal(http.StatusBadRequest, w.Code)
}

func (suite *HandlerTestSuite) TestCreateTask_RepositoryError() {
	c, w := setupGinContext()

	reqBody := CreateTaskRequest{
		Name:   "New Task",
		Status: &[]Status{StatusIncomplete}[0],
	}
	reqBytes, _ := json.Marshal(reqBody)

	c.Request = httptest.NewRequest("POST", "/tasks", bytes.NewBuffer(reqBytes))
	c.Request.Header.Set("Content-Type", "application/json")

	suite.mockRepo.EXPECT().CreateTask(gomock.Any()).Return(nil, errors.New("database error"))

	suite.handler.CreateTask(c)

	suite.Equal(http.StatusInternalServerError, w.Code)
}

func (suite *HandlerTestSuite) TestUpdateTask_Success() {
	c, w := setupGinContext()

	// Set up URI parameters
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	reqBody := UpdateTaskRequest{
		Name:   "Updated Task",
		Status: &[]Status{StatusCompleted}[0],
	}
	reqBytes, _ := json.Marshal(reqBody)

	c.Request = httptest.NewRequest("PUT", "/tasks/1", bytes.NewBuffer(reqBytes))
	c.Request.Header.Set("Content-Type", "application/json")

	expectedTask := &Task{
		ID:     1,
		Name:   "Updated Task",
		Status: StatusCompleted,
	}

	suite.mockRepo.EXPECT().UpdateTask(1, reqBody).Return(expectedTask, nil)

	suite.handler.UpdateTask(c)

	suite.Equal(http.StatusOK, w.Code)

	var response Task
	err := json.Unmarshal(w.Body.Bytes(), &response)
	suite.NoError(err)
	suite.Equal(expectedTask, &response)
}

func (suite *HandlerTestSuite) TestUpdateTask_InvalidTaskIDInURI() {
	c, w := setupGinContext()

	// Set up invalid URI parameters
	c.Params = gin.Params{{Key: "id", Value: "invalid"}}

	reqBody := UpdateTaskRequest{
		Name:   "Updated Task",
		Status: &[]Status{StatusCompleted}[0],
	}
	reqBytes, _ := json.Marshal(reqBody)

	c.Request = httptest.NewRequest("PUT", "/tasks/invalid", bytes.NewBuffer(reqBytes))
	c.Request.Header.Set("Content-Type", "application/json")

	suite.handler.UpdateTask(c)

	suite.Equal(http.StatusBadRequest, w.Code)
}

func (suite *HandlerTestSuite) TestUpdateTask_InvalidRequestBody() {
	c, w := setupGinContext()

	// Set up URI parameters
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	invalidJSON := `{"name": "Task", "status": "invalid"}`
	c.Request = httptest.NewRequest("PUT", "/tasks/1", bytes.NewBufferString(invalidJSON))
	c.Request.Header.Set("Content-Type", "application/json")

	suite.handler.UpdateTask(c)

	suite.Equal(http.StatusBadRequest, w.Code)
}

func (suite *HandlerTestSuite) TestUpdateTask_TaskNotFound() {
	c, w := setupGinContext()

	// Set up URI parameters
	c.Params = gin.Params{{Key: "id", Value: "999"}}

	reqBody := UpdateTaskRequest{
		Name:   "Updated Task",
		Status: &[]Status{StatusCompleted}[0],
	}
	reqBytes, _ := json.Marshal(reqBody)

	c.Request = httptest.NewRequest("PUT", "/tasks/999", bytes.NewBuffer(reqBytes))
	c.Request.Header.Set("Content-Type", "application/json")

	suite.mockRepo.EXPECT().UpdateTask(999, reqBody).Return(nil, ErrTaskNotFound)

	suite.handler.UpdateTask(c)

	suite.Equal(http.StatusNotFound, w.Code)
}

func (suite *HandlerTestSuite) TestUpdateTask_InvalidTaskIDError() {
	c, w := setupGinContext()

	// Set up URI parameters
	c.Params = gin.Params{{Key: "id", Value: "0"}}

	reqBody := UpdateTaskRequest{
		Name:   "Updated Task",
		Status: &[]Status{StatusCompleted}[0],
	}
	reqBytes, _ := json.Marshal(reqBody)

	c.Request = httptest.NewRequest("PUT", "/tasks/0", bytes.NewBuffer(reqBytes))
	c.Request.Header.Set("Content-Type", "application/json")

	suite.handler.UpdateTask(c)

	suite.Equal(http.StatusBadRequest, w.Code)
}

func (suite *HandlerTestSuite) TestUpdateTask_RepositoryError() {
	c, w := setupGinContext()

	// Set up URI parameters
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	reqBody := UpdateTaskRequest{
		Name:   "Updated Task",
		Status: &[]Status{StatusCompleted}[0],
	}
	reqBytes, _ := json.Marshal(reqBody)

	c.Request = httptest.NewRequest("PUT", "/tasks/1", bytes.NewBuffer(reqBytes))
	c.Request.Header.Set("Content-Type", "application/json")

	suite.mockRepo.EXPECT().UpdateTask(1, reqBody).Return(nil, errors.New("database error"))

	suite.handler.UpdateTask(c)

	suite.Equal(http.StatusInternalServerError, w.Code)
}

func (suite *HandlerTestSuite) TestDeleteTask_Success() {
	c, w := setupGinContext()

	// Set up URI parameters
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	c.Request = httptest.NewRequest("DELETE", "/tasks/1", nil)

	suite.mockRepo.EXPECT().DeleteTaskByID(1).Return(nil)

	suite.handler.DeleteTask(c)

	suite.Equal(http.StatusOK, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	suite.NoError(err)
	suite.Equal("Task deleted successfully", response["message"])
}

func (suite *HandlerTestSuite) TestDeleteTask_InvalidTaskIDInURI() {
	c, w := setupGinContext()

	// Set up invalid URI parameters
	c.Params = gin.Params{{Key: "id", Value: "invalid"}}

	c.Request = httptest.NewRequest("DELETE", "/tasks/invalid", nil)

	suite.handler.DeleteTask(c)

	suite.Equal(http.StatusBadRequest, w.Code)
}

func (suite *HandlerTestSuite) TestDeleteTask_TaskNotFound() {
	c, w := setupGinContext()

	// Set up URI parameters
	c.Params = gin.Params{{Key: "id", Value: "999"}}

	c.Request = httptest.NewRequest("DELETE", "/tasks/999", nil)

	suite.mockRepo.EXPECT().DeleteTaskByID(999).Return(ErrTaskNotFound)

	suite.handler.DeleteTask(c)

	suite.Equal(http.StatusNotFound, w.Code)
}

func (suite *HandlerTestSuite) TestDeleteTask_RepositoryError() {
	c, w := setupGinContext()

	// Set up URI parameters
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	c.Request = httptest.NewRequest("DELETE", "/tasks/1", nil)

	suite.mockRepo.EXPECT().DeleteTaskByID(1).Return(errors.New("database error"))

	suite.handler.DeleteTask(c)

	suite.Equal(http.StatusInternalServerError, w.Code)
}

func TestHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(HandlerTestSuite))
}
