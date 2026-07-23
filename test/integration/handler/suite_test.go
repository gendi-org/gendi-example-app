package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/suite"

	"github.com/gendi-org/gendi/parameters"

	"github.com/gendi-org/gendi-example-app/test/integration/di"
	"github.com/gendi-org/gendi-example-app/test/integration/testutils"
)

type APISuite struct {
	suite.Suite
	ctx  context.Context
	pg   *testutils.PostgresContainer
	pool *pgxpool.Pool
	srv  *httptest.Server
}

func TestAPISuite(t *testing.T) { suite.Run(t, new(APISuite)) }

func (s *APISuite) SetupSuite() {
	s.ctx = context.Background()
	pg, err := testutils.NewPostgresContainer(s.ctx)
	s.Require().NoError(err)
	s.pg = pg

	pool, err := pgxpool.New(s.ctx, pg.DSN)
	s.Require().NoError(err)
	s.pool = pool
	s.Require().NoError(testutils.RunMigrations(s.ctx, pool))
}

func (s *APISuite) TearDownSuite() {
	if s.pool != nil {
		s.pool.Close()
	}
	if s.pg != nil {
		_ = s.pg.Terminate(s.ctx)
	}
}

func (s *APISuite) SetupTest() {
	s.Require().NoError(s.pg.Reset(s.ctx, s.pool))

	container := di.NewContainer(
		parameters.NewProviderComposite(
			di.DefaultContainerParameters,
			parameters.NewProviderMap(map[string]any{
				"pgsql_dsn":   s.pg.DSN,
				"app_version": "test",
			}),
		),
	)
	s.srv = httptest.NewServer(container.MustHttpHandler())
}

func (s *APISuite) TearDownTest() {
	if s.srv != nil {
		s.srv.Close()
	}
}

// do sends a JSON request to the suite server and returns the response.
func (s *APISuite) do(method, path string, body any) *http.Response {
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		s.Require().NoError(err)
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, s.srv.URL+path, reader)
	s.Require().NoError(err)
	resp, err := s.srv.Client().Do(req)
	s.Require().NoError(err)
	return resp
}

func (s *APISuite) decode(resp *http.Response, v any) {
	defer resp.Body.Close()
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(v))
}
