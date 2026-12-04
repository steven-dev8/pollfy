package postgres_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"pollfy/internal/domain"
	"pollfy/internal/handler"
	"pollfy/internal/repository/postgres"
	"pollfy/internal/service"
	"pollfy/migrations"
)

func pointer[T any](v T) *T { return &v }

func database(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL não configurada; integração requer PostgreSQL real")
	}
	ctx := t.Context()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("pollfy_test_%d", time.Now().UnixNano())
	if _, err = admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE"); err != nil {
			t.Error(err)
		}
		admin.Close()
	})
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	q.Set("application_name", schema)
	u.RawQuery = q.Encode()
	// Reapplying verifies versioning/idempotence as used on every API startup.
	for range 2 {
		if err = migrations.Up(ctx, u.String()); err != nil {
			t.Fatal(err)
		}
	}
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func create(t *testing.T, s *service.Service, multiple, anonymous bool) (service.Created, domain.PollView) {
	t.Helper()
	c, err := s.Create(t.Context(), service.CreateInput{Question: " Escolha ", Type: "text", Anonymous: &anonymous, AllowMultiple: multiple,
		Options: []service.OptionInput{{Text: pointer(" A ")}, {Text: pointer("B")}, {Text: pointer("C")}}})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Get(t.Context(), c.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	return c, p
}

func results(t *testing.T, s *service.Service, c service.Created) domain.Results {
	t.Helper()
	r, err := s.Results(t.Context(), c.ID, "", c.AdminToken)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestPostgresVoting(t *testing.T) {
	pool := database(t)
	s := service.New(postgres.New(pool))
	ctx := t.Context()
	t.Run("simultaneous_single_votes_and_edit", func(t *testing.T) {
		c, p := create(t, s, false, true)
		browser := service.RandomID(32)
		const workers = 32
		start := make(chan struct{})
		errs := make(chan error, workers)
		var wg sync.WaitGroup
		for i := range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				_, err := s.Vote(ctx, c.ID, browser, service.VoteInput{OptionID: p.Options[i%2].ID, Name: pointer("discard me")})
				errs <- err
			}()
		}
		close(start)
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatal(err)
			}
		}
		if r := results(t, s, c); r.Total != 1 || r.Options[2].Count != 0 {
			t.Fatalf("counts: %+v", r)
		}
		before, err := s.Get(ctx, c.ID, browser)
		if err != nil {
			t.Fatal(err)
		}
		if !before.HasVoted || !before.Editable || before.PreviousVote == nil {
			t.Fatalf("view: %+v", before)
		}
		v, err := s.Vote(ctx, c.ID, browser, service.VoteInput{OptionID: p.Options[2].ID})
		if err != nil {
			t.Fatal(err)
		}
		if v.ID != before.PreviousVote.ID {
			t.Fatal("edit created a new vote")
		}
		r := results(t, s, c)
		if r.Total != 1 || r.Options[2].Count != 1 || r.Options[0].Count != 0 || r.Options[1].Count != 0 {
			t.Fatalf("edit counts: %+v", r)
		}
		var storedName *string
		if err = pool.QueryRow(ctx, "SELECT name FROM votes WHERE poll_id=$1", c.ID).Scan(&storedName); err != nil || storedName != nil {
			t.Fatalf("anonymous name persisted: %v %v", storedName, err)
		}
		if r.Options[0].Names != nil {
			t.Fatal("anonymous results contain names")
		}
	})
	t.Run("repeated_identified_votes", func(t *testing.T) {
		c, p := create(t, s, true, false)
		browser := service.RandomID(32)
		if _, err := s.Vote(ctx, c.ID, browser, service.VoteInput{OptionID: p.Options[0].ID}); !errors.Is(err, domain.ErrInvalid) {
			t.Fatalf("missing name: %v", err)
		}
		for _, name := range []string{"  ", "Ana\nMaria", strings.Repeat("a", 101)} {
			if _, err := s.Vote(ctx, c.ID, browser, service.VoteInput{OptionID: p.Options[0].ID, Name: &name}); !errors.Is(err, domain.ErrInvalid) {
				t.Fatalf("bad name: %v", err)
			}
		}
		for range 3 {
			if _, err := s.Vote(ctx, c.ID, browser, service.VoteInput{OptionID: p.Options[0].ID, Name: pointer(" Ana ")}); err != nil {
				t.Fatal(err)
			}
		}
		r, err := s.Results(ctx, c.ID, browser, "")
		if err != nil || r.Total != 3 {
			t.Fatalf("repeated: %+v %v", r, err)
		}
		if r.Options[0].Names == nil || len(*r.Options[0].Names) != 3 || (*r.Options[0].Names)[0] != "Ana" {
			t.Fatalf("names: %+v", r)
		}
		view, err := s.Get(ctx, c.ID, browser)
		if err != nil || !view.HasVoted || view.Editable || view.PreviousVote != nil {
			t.Fatalf("repeat view: %+v %v", view, err)
		}
	})
	t.Run("foreign_poll_option_service_and_database", func(t *testing.T) {
		c, _ := create(t, s, false, true)
		_, other := create(t, s, false, true)
		if _, err := s.Vote(ctx, c.ID, service.RandomID(32), service.VoteInput{OptionID: other.Options[0].ID}); !errors.Is(err, domain.ErrInvalid) {
			t.Fatalf("service: %v", err)
		}
		_, err := pool.Exec(ctx, `WITH v AS (INSERT INTO votes(poll_id,browser_id,allow_multiple,anonymous) VALUES($1,$3,false,true) RETURNING id) INSERT INTO vote_options(vote_id,poll_id,option_id) SELECT id,$1,$2 FROM v`, c.ID, other.Options[0].ID, service.RandomID(32))
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
			t.Fatalf("expected foreign key failure: %v", err)
		}
	})
	t.Run("visibility_and_idempotent_close", func(t *testing.T) {
		c, p := create(t, s, false, true)
		browser := service.RandomID(32)
		if _, err := s.Results(ctx, c.ID, "", ""); !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("public open: %v", err)
		}
		if _, err := s.Results(ctx, c.ID, "", "wrong"); !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("invalid administration credential: %v", err)
		}
		if r := results(t, s, c); r.Total != 0 || len(r.Options) != 3 {
			t.Fatalf("empty: %+v", r)
		}
		if err := s.Close(ctx, c.ID, "wrong"); !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatal(err)
		}
		if _, err := s.Vote(ctx, c.ID, browser, service.VoteInput{OptionID: p.Options[0].ID}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Results(ctx, c.ID, browser, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Results(ctx, c.ID, browser, "wrong"); !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("voter cookie must not authorize an invalid admin token: %v", err)
		}
		if _, err := s.Results(ctx, c.ID, service.RandomID(32), ""); !errors.Is(err, domain.ErrForbidden) {
			t.Fatal(err)
		}
		if err := s.Close(ctx, c.ID, c.AdminToken); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Results(ctx, c.ID, browser, "wrong"); !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("public results must not authorize an invalid admin token: %v", err)
		}
		first, err := s.Get(ctx, c.ID, browser)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Close(ctx, c.ID, c.AdminToken); err != nil {
			t.Fatal(err)
		}
		second, err := s.Get(ctx, c.ID, browser)
		if err != nil || !first.ClosedAt.Equal(*second.ClosedAt) || second.Editable || second.Status != "closed" {
			t.Fatalf("idempotence: %+v %v", second, err)
		}
		for _, voter := range []string{browser, service.RandomID(32)} {
			if _, err := s.Vote(ctx, c.ID, voter, service.VoteInput{OptionID: p.Options[1].ID}); !errors.Is(err, domain.ErrClosed) {
				t.Fatal(err)
			}
		}
		if r, err := s.Results(ctx, c.ID, "", ""); err != nil || r.Total != 1 {
			t.Fatalf("public closed: %+v %v", r, err)
		}
	})
	t.Run("expiry_while_waiting_for_poll_lock", func(t *testing.T) {
		c, p := create(t, s, false, true)
		browser := service.RandomID(32)
		if _, err := s.Vote(ctx, c.ID, browser, service.VoteInput{OptionID: p.Options[0].ID}); err != nil {
			t.Fatal(err)
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err = tx.Exec(ctx, "SELECT id FROM polls WHERE id=$1 FOR UPDATE", c.ID); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := s.Vote(ctx, c.ID, browser, service.VoteInput{OptionID: p.Options[1].ID})
			done <- err
		}()
		waitForLock(t, pool)
		if _, err = tx.Exec(ctx, "UPDATE polls SET expires_at=clock_timestamp()-interval '1 second' WHERE id=$1", c.ID); err != nil {
			t.Fatal(err)
		}
		if err = tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		if err = <-done; !errors.Is(err, domain.ErrClosed) {
			t.Fatalf("expired waiter: %v", err)
		}
		if _, err = s.Vote(ctx, c.ID, service.RandomID(32), service.VoteInput{OptionID: p.Options[1].ID}); !errors.Is(err, domain.ErrClosed) {
			t.Fatal(err)
		}
		r, err := s.Results(ctx, c.ID, "", "")
		if err != nil || r.Status != "expired" || r.Total != 1 || r.Options[0].Count != 1 {
			t.Fatalf("expiry: %+v %v", r, err)
		}
	})
	t.Run("closing_races_with_votes", func(t *testing.T) {
		c, p := create(t, s, true, true)
		start := make(chan struct{})
		votes := make(chan error, 32)
		closed := make(chan error, 1)
		for range 32 {
			go func() {
				<-start
				_, err := s.Vote(ctx, c.ID, service.RandomID(32), service.VoteInput{OptionID: p.Options[0].ID})
				votes <- err
			}()
		}
		go func() { <-start; closed <- s.Close(ctx, c.ID, c.AdminToken) }()
		close(start)
		if err := <-closed; err != nil {
			t.Fatal(err)
		}
		var accepted int64
		for range 32 {
			err := <-votes
			if err == nil {
				accepted++
			} else if !errors.Is(err, domain.ErrClosed) {
				t.Fatal(err)
			}
		}
		r := results(t, s, c)
		if r.Total != accepted || r.Status != "closed" {
			t.Fatalf("race: %+v accepted=%d", r, accepted)
		}
		if _, err := s.Vote(ctx, c.ID, service.RandomID(32), service.VoteInput{OptionID: p.Options[0].ID}); !errors.Is(err, domain.ErrClosed) {
			t.Fatal(err)
		}
	})
	t.Run("close_waits_for_inflight_vote", func(t *testing.T) {
		c, p := create(t, s, false, true)
		repo := postgres.New(pool)
		done := make(chan error, 1)
		err := repo.WithPoll(ctx, c.ID, func(tx service.LockedPoll) error {
			if _, err := tx.SaveVote(ctx, service.RandomID(32), []string{p.Options[0].ID}, nil); err != nil {
				return err
			}
			go func() { done <- s.Close(ctx, c.ID, c.AdminToken) }()
			waitForLock(t, pool)
			select {
			case err := <-done:
				return fmt.Errorf("close completed before vote commit: %v", err)
			default:
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if err = <-done; err != nil {
			t.Fatal(err)
		}
		if r := results(t, s, c); r.Total != 1 || r.Status != "closed" {
			t.Fatalf("serialized: %+v", r)
		}
	})
	t.Run("schedule_roundtrip_order_and_timezone", func(t *testing.T) {
		start, _ := time.Parse(time.RFC3339, "2020-01-01T15:00:00-03:00")
		end := start.Add(3 * time.Hour)
		c, err := s.Create(ctx, service.CreateInput{Question: "Quando?", Type: "schedule", Options: []service.OptionInput{{StartsAt: &start, EndsAt: &end}, {StartsAt: &start}}})
		if err != nil {
			t.Fatal(err)
		}
		p, err := s.Get(ctx, c.ID, "")
		if err != nil {
			t.Fatal(err)
		}
		if p.Status != "open" || !p.Options[0].StartsAt.Equal(start) || !p.Options[0].EndsAt.Equal(end) || p.Options[1].EndsAt != nil {
			t.Fatalf("schedule: %+v", p)
		}
		if _, err = s.Vote(ctx, c.ID, service.RandomID(32), service.VoteInput{OptionID: p.Options[1].ID}); err != nil {
			t.Fatal(err)
		}
		if r := results(t, s, c); r.Options[1].Count != 1 {
			t.Fatal(r)
		}
	})
}

func waitForLock(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var blocked bool
		err := pool.QueryRow(t.Context(), `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE application_name=current_setting('application_name') AND wait_event_type='Lock' AND pid<>pg_backend_pid())`).Scan(&blocked)
		if err != nil {
			t.Fatal(err)
		}
		if blocked {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("operation did not block on poll row")
}

func request(t *testing.T, client *http.Client, method, target, body, token string, status int, out any) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, target, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != status {
		t.Fatalf("%s %s: got %d want %d: %s", method, target, resp.StatusCode, status, data)
	}
	if out != nil {
		if err = json.Unmarshal(data, out); err != nil {
			t.Fatalf("decode %s: %v", data, err)
		}
	}
	if strings.Contains(string(data), "admin_hash") {
		t.Fatal("hash leaked")
	}
	return resp
}

func TestHTTPPostgresFlow(t *testing.T) {
	pool := database(t)
	s := service.New(postgres.New(pool))
	server := httptest.NewServer(handler.New(s, pool.Ping, false))
	defer server.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	public := &http.Client{}
	request(t, public, "GET", server.URL+"/healthz", "", "", 200, nil)
	var c service.Created
	request(t, client, "POST", server.URL+"/api/polls", `{"question":"Escolha","type":"text","options":[{"text":"A"},{"text":"B"}]}`, "", 201, &c)
	base := server.URL + "/api/polls/" + c.ID
	var p domain.PollView
	resp := request(t, client, "GET", base, "", "", 200, &p)
	if len(resp.Cookies()) != 1 {
		t.Fatal("cookie not issued")
	}
	cookie := resp.Cookies()[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Secure || cookie.MaxAge <= 0 || cookie.Path != "/" {
		t.Fatalf("cookie: %+v", cookie)
	}
	request(t, public, "GET", base+"/results", "", "", 403, nil)
	request(t, public, "GET", base+"/results", "", c.AdminToken, 200, nil)
	vote := fmt.Sprintf(`{"option_id":%q,"name":"must disappear"}`, p.Options[0].ID)
	request(t, public, "POST", base+"/votes", vote, "", 400, nil)
	var v domain.Vote
	request(t, client, "POST", base+"/votes", vote, "", 200, &v)
	if v.Name != nil {
		t.Fatal("anonymous name leaked")
	}
	resp = request(t, client, "GET", base, "", "", 200, &p)
	if len(resp.Cookies()) != 0 || p.PreviousVote == nil || p.PreviousVote.ID != v.ID || !p.HasVoted {
		t.Fatal("browser identity not preserved")
	}
	request(t, client, "GET", base+"/results", "", "", 200, nil)
	request(t, public, "GET", base+"/results", "", "", 403, nil)
	request(t, client, "POST", base+"/close", "", "bad", 401, nil)
	request(t, client, "POST", base+"/close", "", c.AdminToken, 204, nil)
	request(t, client, "POST", base+"/close", "", c.AdminToken, 204, nil)
	request(t, client, "POST", base+"/votes", vote, "", 409, nil)
	request(t, public, "GET", base+"/results", "", "", 200, nil)
	for _, body := range []string{
		`{"question":"x","type":"text","options":[{"text":"a"},{"text":"b"}],"typo":true}`,
		`{"question":"x"} {}`, `null`,
		`{"question":"x","type":"schedule","options":[{"starts_at":"2027-01-01T15:00:00"},{"starts_at":"2027-01-02T15:00:00Z"}]}`,
	} {
		request(t, client, "POST", server.URL+"/api/polls", body, "", 400, nil)
	}
	request(t, client, "POST", server.URL+"/api/polls", `{"question":"`+strings.Repeat("a", 70<<10)+`"}`, "", 413, nil)
	request(t, client, "GET", server.URL+"/api/polls/nonexistent", "", "", 404, nil)
	request(t, client, "POST", server.URL+"/api/polls", `{"question":"Agenda","type":"schedule","options":[{"starts_at":"2027-01-01T15:00:00-03:00","ends_at":"2027-01-01T18:00:00-03:00"},{"starts_at":"2027-01-02T18:00:00Z"}]}`, "", 201, nil)
	// Test production cookie attributes without depending on a browser accepting HTTP Secure cookies.
	req := httptest.NewRequest("GET", "/api/polls/"+c.ID, nil)
	rec := httptest.NewRecorder()
	handler.New(s, pool.Ping, true).ServeHTTP(rec, req)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || cookies[0].Name != "__Host-pollfy_browser" {
		t.Fatal("production cookie is not secure")
	}
	req = httptest.NewRequest("POST", "/api/polls", bytes.NewBufferString(`{}`))
	req.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	handler.New(s, pool.Ping, false).ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatal("cross-origin write accepted")
	}
}

func TestTimezonePersistence(t *testing.T) {
	pool := database(t)
	svc := service.New(postgres.New(pool))
	for _, zone := range []string{"", "America/New_York"} {
		start := time.Date(2030, 11, 29, 23, 0, 0, 0, time.FixedZone("NY", -5*3600))
		end := start.Add(3 * time.Hour)
		next := end.Add(time.Hour)
		created, err := svc.Create(t.Context(), service.CreateInput{Question: "Quando?", Type: "schedule", Timezone: zone, Options: []service.OptionInput{{StartsAt: &start, EndsAt: &end}, {StartsAt: &next}}})
		if err != nil {
			t.Fatal(err)
		}
		got, err := svc.Get(t.Context(), created.ID, "browser")
		if err != nil {
			t.Fatal(err)
		}
		expected := zone
		if expected == "" {
			expected = "America/Sao_Paulo"
		}
		if got.Timezone != expected || !got.Options[0].StartsAt.Equal(start) || !got.Options[0].EndsAt.Equal(end) {
			t.Fatalf("timezone roundtrip: %+v", got)
		}
	}
	// A legacy writer that omits the new column gets the migration's default.
	_, err := pool.Exec(t.Context(), `INSERT INTO polls (id,question,type,anonymous,allow_multiple,admin_hash) VALUES ('legacy-timezone','Old poll','text',true,false,$1)`, make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	var zone string
	if err = pool.QueryRow(t.Context(), `SELECT timezone FROM polls WHERE id='legacy-timezone'`).Scan(&zone); err != nil || zone != "America/Sao_Paulo" {
		t.Fatalf("legacy default: %q %v", zone, err)
	}
}

func TestMultipleChoices(t *testing.T) {
	pool := database(t)
	s := service.New(postgres.New(pool))
	ctx := t.Context()
	for _, repeated := range []bool{false, true} {
		for _, anonymous := range []bool{false, true} {
			c, err := s.Create(ctx, service.CreateInput{Question: "Choose", Type: "text", Anonymous: &anonymous, AllowMultiple: repeated, AllowMultipleChoices: true, Options: []service.OptionInput{{Text: pointer("A")}, {Text: pointer("B")}, {Text: pointer("C")}}})
			if err != nil {
				t.Fatal(err)
			}
			browser := service.RandomID(32)
			p, err := s.Get(ctx, c.ID, browser)
			if err != nil || !p.AllowMultipleChoices {
				t.Fatalf("flag: %+v %v", p, err)
			}
			if _, err = s.Results(ctx, c.ID, browser, ""); !errors.Is(err, domain.ErrForbidden) {
				t.Fatal(err)
			}
			first, err := s.Vote(ctx, c.ID, browser, service.VoteInput{OptionIDs: []string{p.Options[1].ID, p.Options[0].ID}, Name: pointer(" Ana ")})
			if err != nil || len(first.OptionIDs) != 2 || first.OptionIDs[0] != p.Options[0].ID {
				t.Fatalf("vote: %+v %v", first, err)
			}
			r, err := s.Results(ctx, c.ID, browser, "")
			if err != nil || r.Total != 1 || r.Options[0].Count != 1 || r.Options[1].Count != 1 || r.Options[2].Count != 0 {
				t.Fatalf("results: %+v %v", r, err)
			}
			if anonymous && r.Options[0].Names != nil {
				t.Fatal("anonymous names")
			}
			if !anonymous && (*r.Options[1].Names)[0] != "Ana" {
				t.Fatal("identified names")
			}
			view, err := s.Get(ctx, c.ID, browser)
			if err != nil {
				t.Fatal(err)
			}
			if !repeated && (view.PreviousVote == nil || len(view.PreviousVote.OptionIDs) != 2) {
				t.Fatal("previous selections missing")
			}
			second, err := s.Vote(ctx, c.ID, browser, service.VoteInput{OptionID: p.Options[2].ID, Name: pointer("Ana")})
			if err != nil {
				t.Fatal(err)
			}
			r = results(t, s, c)
			if repeated {
				if r.Total != 2 || second.ID == first.ID || r.Options[0].Count != 1 {
					t.Fatal(r)
				}
			} else if r.Total != 1 || second.ID != first.ID || r.Options[0].Count != 0 || r.Options[2].Count != 1 {
				t.Fatal(r)
			}
			_, other := create(t, s, false, true)
			for _, ids := range [][]string{nil, {}, {p.Options[0].ID, p.Options[0].ID}, {p.Options[0].ID, other.Options[0].ID}} {
				if _, err = s.Vote(ctx, c.ID, browser, service.VoteInput{OptionIDs: ids, Name: pointer("Ana")}); !errors.Is(err, domain.ErrInvalid) {
					t.Fatalf("invalid options: %v", err)
				}
			}
			before := results(t, s, c)
			if before.Total != r.Total {
				t.Fatal("invalid vote altered total")
			}
			// Database also rejects options from another poll, with no partial update.
			_, err = pool.Exec(ctx, `INSERT INTO vote_options(vote_id,poll_id,option_id) VALUES($1,$2,$3)`, second.ID, c.ID, other.Options[0].ID)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
				t.Fatalf("FK: %v", err)
			}
			if err = s.Close(ctx, c.ID, c.AdminToken); err != nil {
				t.Fatal(err)
			}
			if _, err = s.Vote(ctx, c.ID, browser, service.VoteInput{OptionIDs: []string{p.Options[0].ID, p.Options[1].ID}, Name: pointer("Ana")}); !errors.Is(err, domain.ErrClosed) {
				t.Fatal(err)
			}
		}
	}
	// Concurrent edits must replace a complete ballot, never accumulate selections.
	c, p := create(t, s, false, true)
	if _, err := pool.Exec(ctx, `UPDATE polls SET allow_multiple_choices=true WHERE id=$1`, c.ID); err != nil {
		t.Fatal(err)
	}
	browser := service.RandomID(32)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.Vote(ctx, c.ID, browser, service.VoteInput{OptionIDs: []string{p.Options[i%2].ID, p.Options[2].ID}})
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	r := results(t, s, c)
	if r.Total != 1 || r.Options[0].Count+r.Options[1].Count != 1 || r.Options[2].Count != 1 {
		t.Fatal(r)
	}
}

func TestMultipleChoicesMigrationPreservesVotes(t *testing.T) {
	pool := database(t)
	ctx := t.Context()
	migration, err := os.ReadFile("../../../migrations/00003_multiple_choices.sql")
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(string(migration), "-- +goose Down")
	// Start with the pre-migration schema and a real legacy vote.
	if _, err = pool.Exec(ctx, parts[1]); err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO polls(id,question,type,admin_hash) VALUES('legacy','Old poll','text',decode(repeat('00',32),'hex'));
 INSERT INTO poll_options(id,poll_id,type,position,text) VALUES('old-a','legacy','text',0,'A'),('old-b','legacy','text',1,'B');
 INSERT INTO votes(poll_id,option_id,browser_id,allow_multiple,anonymous) VALUES('legacy','old-a',repeat('x',43),false,true);`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, parts[0]); err != nil {
		t.Fatal(err)
	}
	s := service.New(postgres.New(pool))
	p, err := s.Get(ctx, "legacy", strings.Repeat("x", 43))
	if err != nil || p.AllowMultipleChoices || p.PreviousVote == nil || len(p.PreviousVote.OptionIDs) != 1 || p.PreviousVote.OptionIDs[0] != "old-a" {
		t.Fatalf("legacy: %+v %v", p, err)
	}
	r, err := s.Results(ctx, "legacy", strings.Repeat("x", 43), "")
	if err != nil || r.Total != 1 || r.Options[0].Count != 1 {
		t.Fatalf("legacy results: %+v %v", r, err)
	}
}

func TestHTTPMultipleChoices(t *testing.T) {
	pool := database(t)
	server := httptest.NewServer(handler.New(service.New(postgres.New(pool)), pool.Ping, false))
	defer server.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	var c service.Created
	request(t, client, "POST", server.URL+"/api/polls", `{"question":"Choose","type":"text","allow_multiple_choices":true,"options":[{"text":"A"},{"text":"B"}]}`, "", 201, &c)
	base := server.URL + "/api/polls/" + c.ID
	var p domain.PollView
	request(t, client, "GET", base, "", "", 200, &p)
	if !p.AllowMultipleChoices {
		t.Fatal("flag lost")
	}
	var v domain.Vote
	request(t, client, "POST", base+"/votes", fmt.Sprintf(`{"option_ids":[%q,%q]}`, p.Options[0].ID, p.Options[1].ID), "", 200, &v)
	if len(v.OptionIDs) != 2 || v.OptionID != "" {
		t.Fatal(v)
	}
	request(t, client, "GET", base, "", "", 200, &p)
	if p.PreviousVote == nil || len(p.PreviousVote.OptionIDs) != 2 {
		t.Fatal(p)
	}
}
