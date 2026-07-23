package handler_test

import (
	"net/http"
	"strconv"
)

func (s *APISuite) TestHealthz() {
	resp := s.do(http.MethodGet, "/healthz", nil)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)
	s.Equal("test", resp.Header.Get("X-App-Version")) // version-header decorator
}

func (s *APISuite) TestCreateUserThenTask() {
	resp := s.do(http.MethodPost, "/api/v1/users", map[string]string{"email": "a@b.c"})
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created struct {
		ID int64 `json:"id"`
	}
	s.decode(resp, &created)
	s.Require().NotZero(created.ID)

	// Task for an existing user succeeds.
	path := "/api/v1/users/" + strconv.FormatInt(created.ID, 10) + "/tasks"
	tResp := s.do(http.MethodPost, path, map[string]string{"title": "write docs"})
	s.Equal(http.StatusCreated, tResp.StatusCode)
	tResp.Body.Close()

	// Task for a missing user is rejected (task.service -> user.service cross-slice check).
	bad := s.do(http.MethodPost, "/api/v1/users/99999/tasks", map[string]string{"title": "x"})
	s.Equal(http.StatusBadRequest, bad.StatusCode)
	bad.Body.Close()
}

func (s *APISuite) TestCreateUserRejectsEmptyEmail() {
	resp := s.do(http.MethodPost, "/api/v1/users", map[string]string{"email": ""})
	defer resp.Body.Close()
	s.Equal(http.StatusBadRequest, resp.StatusCode)
}

func (s *APISuite) TestCreateDuplicateUserRejected() {
	first := s.do(http.MethodPost, "/api/v1/users", map[string]string{"email": "dup@b.c"})
	s.Require().Equal(http.StatusCreated, first.StatusCode)
	first.Body.Close()

	dup := s.do(http.MethodPost, "/api/v1/users", map[string]string{"email": "dup@b.c"})
	defer dup.Body.Close()
	s.Equal(http.StatusBadRequest, dup.StatusCode)
}
