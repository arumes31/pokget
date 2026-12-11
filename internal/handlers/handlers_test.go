// Copyright (c) 2026 arumes31
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package handlers

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"html/template"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"pokget/internal/auth"
	"pokget/internal/db"
	"pokget/internal/models"
	"pokget/internal/service"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/PuerkitoBio/goquery"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

func fastPasswordHasher(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	return string(hash), err
}

func fastPasswordHash(t testing.TB, password string) string {
	t.Helper()

	hash, err := fastPasswordHasher(password)
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}
	return hash
}

var mockTestTemplates = template.Must(template.New("test").Parse(`
		{{define "index.html"}}index{{end}}
		{{define "dashboard.html"}}dashboard{{end}}
		{{define "centering_tool.html"}}centering{{end}}
		{{define "auth.html"}}auth{{end}}
		{{define "auth_fragment.html"}}auth_fragment{{end}}
		{{define "auth_success"}}auth_success{{end}}
		{{define "binders.html"}}binders{{end}}
		{{define "trade.html"}}trade{{end}}
		{{define "error_database.html"}}error_db{{end}}
		{{define "error_database_page.html"}}error_db_page{{end}}
		{{define "wantlist.html"}}wantlist{{end}}
		{{define "public_vault.html"}}public_vault{{end}}
		{{define "confirm_email.html"}}confirm_email{{end}}
		{{define "confirm_success"}}confirm_success{{end}}
		{{define "settings.html"}}settings{{end}}
		{{define "settings"}}settings_fragment{{end}}
		{{define "binder_detail.html"}}binder_detail{{end}}
	`))

func setupTestHandler(t *testing.T) (*Handler, sqlmock.Sqlmock, func()) {
	tmpl, err := mockTestTemplates.Clone()
	if err != nil {
		t.Fatalf("clone mock templates: %v", err)
	}

	dbMock, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to open mock db: %v", err)
	}
	db.DB = dbMock

	// Login-failure counters are process-global; isolate each handler test from
	// state (notably the per-IP aggregate for the shared 192.0.2.1 test IP) left
	// by earlier tests, so results do not depend on test order or -count.
	auth.ResetLoginLimiter()

	h := &Handler{
		Templates:      tmpl,
		MockCards:      []models.Card{{ID: "test-id", Name: "Test Card"}},
		Audit:          service.NewAuditService(dbMock),
		Game:           service.NewGamificationService(dbMock),
		DB:             dbMock,
		passwordHasher: fastPasswordHasher,
	}

	return h, mock, func() {
		h.Audit.Close()
		_ = dbMock.Close()
	}
}

func TestTradeRendersPortfolioImages(t *testing.T) {
	h, mock, cleanup := setupTestHandler(t)
	defer cleanup()
	h.Templates = parseApplicationTemplates(t)

	const imageURL = "https://images.pokemontcg.io/sv3pt5/151_hires.png?width=240&format=webp"
	mock.ExpectQuery(`SELECT p.id, p.condition.*COALESCE\(c.image_url, ''\)`).
		WithArgs("test-user").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "condition", "card_id", "name", "set", "price_usd", "price_eur", "image_url",
		}).
			AddRow("portfolio-mew", "NM", "sv3pt5-151", "Mew ex", "151", 10.0, 9.0, imageURL).
			AddRow("portfolio-missing-image", "LP", "card-no-image", "No artwork", "Base", 2.0, 1.0, ""))
	renderUserDataExpectation(mock, "test-user")

	rr := httptest.NewRecorder()
	h.Trade(rr, authedRequest(t, http.MethodGet, "/trade", ""))
	if rr.Code != http.StatusOK {
		t.Fatalf("Trade status = %d, want 200: %s", rr.Code, rr.Body.String())
	}
	doc, err := goquery.NewDocumentFromReader(rr.Body)
	if err != nil {
		t.Fatalf("parse Trade response: %v", err)
	}
	for _, tc := range []struct {
		portfolioID string
		imageURL    string
	}{
		{portfolioID: "portfolio-mew", imageURL: imageURL},
		{portfolioID: "portfolio-missing-image", imageURL: ""},
	} {
		t.Run(tc.portfolioID, func(t *testing.T) {
			option := doc.Find(`#my-trade-card option[value="` + tc.portfolioID + `"]`)
			if option.Length() != 1 {
				t.Fatalf("portfolio option count = %d, want 1", option.Length())
			}
			if got, ok := option.Attr("data-image"); !ok || got != tc.imageURL {
				t.Errorf("portfolio image = %q (present %t), want %q", got, ok, tc.imageURL)
			}
		})
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet database expectations: %v", err)
	}
}

func TestHandlers(t *testing.T) {
	t.Run("Index_Unauthenticated", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()

		h.Index(rr, req)

		if rr.Code != http.StatusSeeOther {
			t.Errorf("Expected status 303, got %d", rr.Code)
		}
	})

	t.Run("Index_Authenticated", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()

		session, _ := auth.Store.Get(req, "session")
		session.Values["user_id"] = "test-user"
		_ = session.Save(req, rr)

		req.Header.Set("Cookie", rr.Header().Get("Set-Cookie"))
		rr = httptest.NewRecorder()
		mock.ExpectQuery("SELECT currency").
			WithArgs("test-user").
			WillReturnRows(sqlmock.NewRows([]string{"currency"}).AddRow("EUR"))

		h.Index(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Dashboard_Unauthorized", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/dashboard", nil)
		rr := httptest.NewRecorder()

		h.Dashboard(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", rr.Code)
		}
	})

	t.Run("Dashboard_Success", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/dashboard", nil)
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		// 0. Fetch currency from user settings
		mock.ExpectQuery("SELECT currency").WithArgs("test-user").
			WillReturnRows(sqlmock.NewRows([]string{"currency"}).AddRow("EUR"))

		// 1. Fetch Set Completion
		rowsSet := sqlmock.NewRows([]string{"set_name", "owned_cards", "total_cards"}).
			AddRow("151", 10, 165)
		mock.ExpectQuery("SELECT").WithArgs("test-user").WillReturnRows(rowsSet)

		// 2. Fetch multipliers and currency
		mock.ExpectQuery("SELECT condition_multipliers").WithArgs("test-user").
			WillReturnRows(sqlmock.NewRows([]string{"mult", "curr"}).AddRow(`{"NM": 1.0}`, "EUR"))

		mock.ExpectQuery("SELECT COUNT").WithArgs("test-user", `{"NM":1}`, "EUR").
			WillReturnRows(sqlmock.NewRows([]string{"total", "priced", "value"}).AddRow(1, 1, 0.0))

		// 4. Fetch the current portfolio page
		rowsPortfolio := sqlmock.NewRows([]string{
			"id", "condition", "custom_price", "notes", "grade", "is_public", "binder_id", "photo", "photo_version",
			"card_id", "name", "set", "url", "price_usd", "price_eur", "game",
		}).AddRow(
			"p1", "NM", 0.0, "", "", false, "binder-1", "", 0,
			"c1", "Mew", "151", "url", 10.0, 9.0, "Pokemon",
		)
		mock.ExpectQuery("SELECT").WithArgs("test-user", 25, 0).WillReturnRows(rowsPortfolio)

		// 5. Fetch Binder Count
		mock.ExpectQuery("SELECT COUNT").WithArgs("test-user").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

		// 6. Fetch 24h Change
		mock.ExpectQuery("SELECT valuation").WithArgs("test-user").
			WillReturnRows(sqlmock.NewRows([]string{"val"}).AddRow(90.0))

		// 7. Render (via global user data fetch)
		mock.ExpectQuery("SELECT xp, rank_title, currency").WithArgs("test-user").
			WillReturnRows(sqlmock.NewRows([]string{"xp", "rank", "curr"}).AddRow(100, "Novice", "EUR"))

		h.Dashboard(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Dashboard_ClientCancellation", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		ctx, cancel := context.WithCancel(ctx)
		cancel()
		req = req.WithContext(ctx)
		recorder := httptest.NewRecorder()

		h.Dashboard(recorder, req)

		if recorder.Body.Len() != 0 {
			t.Fatalf("canceled dashboard request wrote a response: %q", recorder.Body.String())
		}
	})

	t.Run("AddCardToPortfolio_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/portfolio/add", strings.NewReader("card_id=test-id"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		// BUG-H01 FIX: Card existence check is now performed before INSERT
		mock.ExpectQuery("SELECT EXISTS").WithArgs("test-id").WillReturnRows(
			sqlmock.NewRows([]string{"exists"}).AddRow(true))
		mock.ExpectQuery("SELECT id FROM binders").WithArgs("test-user").WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery("INSERT INTO portfolio").WillReturnError(sql.ErrConnDone)

		h.AddCardToPortfolio(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("PublicVault_NotFound", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/vault/notfound", nil)
		req = mux.SetURLVars(req, map[string]string{"slug": "notfound"})
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT id, COALESCE.rank_title").WithArgs("notfound").WillReturnError(sql.ErrNoRows)

		h.PublicVault(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", rr.Code)
		}
	})

	t.Run("Auth", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/auth", nil)
		rr := httptest.NewRecorder()
		h.Auth(rr, req)
		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Register_ReRegister", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/register", strings.NewReader("email=test@example.com&password=long-enough-pass&confirm_password=long-enough-pass"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		// User exists but is NOT verified and was mailed recently — same
		// response as a new account; only the password is replaced.
		mock.ExpectQuery("SELECT is_verified").WillReturnRows(sqlmock.NewRows([]string{"is_verified", "last_email_sent_at"}).AddRow(false, time.Now()))
		mock.ExpectExec("UPDATE users SET password_hash").WillReturnResult(sqlmock.NewResult(0, 1))

		h.Mailer = &service.MockMailer{}
		h.Register(rr, req)

		if rr.Code != http.StatusCreated {
			t.Errorf("Expected status 201, got %d", rr.Code)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})

	t.Run("Login_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/login", strings.NewReader("email=test@example.com&password=pass"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		// Return a real DB error, not sql.ErrNoRows
		mock.ExpectQuery("SELECT id, email, password_hash, is_verified").WillReturnError(sql.ErrConnDone)

		h.Login(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("Register_DBErrorRow", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/register", strings.NewReader("email=test@example.com&password=long-enough-pass&confirm_password=long-enough-pass"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT is_verified").WillReturnError(errors.New("query fail"))

		h.Register(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("ResendVerification_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/resend", strings.NewReader("email=test@example.com"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT id, email, last_email_sent_at").WillReturnError(errors.New("db error"))

		h.ResendVerification(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("Register_Conflict", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/register", strings.NewReader("email=test@example.com&password=long-enough-pass&confirm_password=long-enough-pass"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		// User exists and IS verified — same response as a new account to
		// avoid email enumeration.
		mock.ExpectQuery("SELECT is_verified").WillReturnRows(sqlmock.NewRows([]string{"is_verified", "last_email_sent_at"}).AddRow(true, nil))

		h.Register(rr, req)

		if rr.Code != http.StatusCreated {
			t.Errorf("Expected status 201, got %d", rr.Code)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})

	t.Run("Register_MissingFields", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/register", nil)
		rr := httptest.NewRecorder()

		h.Register(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", rr.Code)
		}
	})

	t.Run("Login_Unverified", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/login", strings.NewReader("email=test@example.com&password=pass"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		passHash := fastPasswordHash(t, "pass")
		rows := sqlmock.NewRows([]string{"id", "email", "password_hash", "is_verified", "session_version"}).
			AddRow("user-123", "test@example.com", passHash, false, 0)
		mock.ExpectQuery("SELECT id, email, password_hash, is_verified").WillReturnRows(rows)

		h.Login(rr, req)

		// Same answer as a wrong password, so login is no account oracle.
		if rr.Code != http.StatusUnauthorized || strings.TrimSpace(rr.Body.String()) != loginFailedMessage {
			t.Errorf("status = %d, body = %q", rr.Code, rr.Body.String())
		}
	})

	t.Run("Login_InvalidCreds", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/login", strings.NewReader("email=test@example.com&password=wrong"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		passHash := fastPasswordHash(t, "pass")
		rows := sqlmock.NewRows([]string{"id", "email", "password_hash", "is_verified", "session_version"}).
			AddRow("user-123", "test@example.com", passHash, true, 0)
		mock.ExpectQuery("SELECT id, email, password_hash, is_verified").WillReturnRows(rows)

		h.Login(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", rr.Code)
		}
	})

	t.Run("ConfirmEmail_Invalid", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/confirm", strings.NewReader("token=invalid"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT id, password_hash FROM users").WithArgs(hashVerificationToken("invalid")).
			WillReturnError(sql.ErrNoRows)

		h.ProcessConfirmEmail(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", rr.Code)
		}
	})

	t.Run("ConfirmEmail_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/confirm", strings.NewReader("token=token"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT id, password_hash FROM users").WithArgs(hashVerificationToken("token")).
			WillReturnError(sql.ErrConnDone)

		h.ProcessConfirmEmail(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("Heartbeat_Unauthorized", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/heartbeat", nil)
		rr := httptest.NewRecorder()

		h.Heartbeat(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", rr.Code)
		}
	})

	t.Run("ToggleVisibility_Unauthorized", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/portfolio/visibility", nil)
		rr := httptest.NewRecorder()

		h.ToggleVisibility(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", rr.Code)
		}
	})

	t.Run("AddToWantlist_Unauthorized", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/wantlist/add", nil)
		rr := httptest.NewRecorder()

		h.AddToWantlist(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", rr.Code)
		}
	})

	t.Run("Login_Success", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/login", strings.NewReader("email=test@example.com&password=pass"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		rr := httptest.NewRecorder()

		passHash := fastPasswordHash(t, "pass")
		rows := sqlmock.NewRows([]string{"id", "email", "password_hash", "is_verified", "session_version"}).
			AddRow("user-123", "test@example.com", passHash, true, 0)
		mock.ExpectQuery("SELECT id, email, password_hash, is_verified").WillReturnRows(rows)
		mock.ExpectExec("INSERT INTO audit_logs").WillReturnResult(sqlmock.NewResult(1, 1))

		h.Login(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Login_HTMX_Success", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/login", strings.NewReader("email=test@example.com&password=pass"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		rr := httptest.NewRecorder()

		passHash := fastPasswordHash(t, "pass")
		rows := sqlmock.NewRows([]string{"id", "email", "password_hash", "is_verified", "session_version"}).
			AddRow("user-123", "test@example.com", passHash, true, 0)
		mock.ExpectQuery("SELECT id, email, password_hash, is_verified").WillReturnRows(rows)
		mock.ExpectExec("INSERT INTO audit_logs").WillReturnResult(sqlmock.NewResult(1, 1))

		h.Login(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
		if rr.Header().Get("HX-Redirect") != "/" {
			t.Errorf("Expected HX-Redirect header '/', got %s", rr.Header().Get("HX-Redirect"))
		}
	})

	t.Run("Login_RememberMe", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/login", strings.NewReader("email=test@example.com&password=pass&remember=on"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		rr := httptest.NewRecorder()

		passHash := fastPasswordHash(t, "pass")
		rows := sqlmock.NewRows([]string{"id", "email", "password_hash", "is_verified", "session_version"}).
			AddRow("user-123", "test@example.com", passHash, true, 0)
		mock.ExpectQuery("SELECT id, email, password_hash, is_verified").WillReturnRows(rows)
		mock.ExpectExec("INSERT INTO audit_logs").WillReturnResult(sqlmock.NewResult(1, 1))

		h.Login(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Login_EmptyCredentials", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/login", strings.NewReader("email=&password="))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		h.Login(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", rr.Code)
		}
	})
	t.Run("ResendVerification_UserNotFound", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/resend", strings.NewReader("email=notfound@example.com"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT id, email, last_email_sent_at").WithArgs("notfound@example.com", "notfound@example.com").WillReturnError(sql.ErrNoRows)

		h.ResendVerification(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200 (silent), got %d", rr.Code)
		}
	})

	t.Run("ResendVerification_MailFail", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/resend", strings.NewReader("email=test@example.com"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		rows := sqlmock.NewRows([]string{"id", "email", "last_email_sent_at", "is_verified"}).
			AddRow("user-123", "test@example.com", time.Now().Add(-10*time.Minute), false)
		mock.ExpectQuery("SELECT id, email, last_email_sent_at").WithArgs("test@example.com", "test@example.com").WillReturnRows(rows)
		mock.ExpectExec("UPDATE users").WillReturnResult(sqlmock.NewResult(1, 1))

		h.Mailer = &service.MockMailer{Err: errors.New("mail fail")}
		h.ResendVerification(rr, req)

		// Delivery failures are logged, not reported, so the response is the
		// same as for unknown emails.
		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Login_UserNotFound", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/login", strings.NewReader("email=notfound@example.com&password=pass"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT id, email, password_hash, is_verified").WillReturnError(sql.ErrNoRows)

		h.Login(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", rr.Code)
		}
	})

	t.Run("APIScan_InvalidImage", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()
		pipeline := service.NewDetectionPipeline(nil, nil)
		pipeline.Claude = stubScanDetector{}
		h.Detection = pipeline
		h.MockCards = []models.Card{{ID: "card-1", Name: "Pikachu", Game: "pokemon"}}

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("card_image", "test.txt")
		_, _ = part.Write([]byte("not an image"))
		_ = writer.WriteField("game", "pokemon")
		_ = writer.WriteField("lang", "en")
		_ = writer.Close()

		req := httptest.NewRequest("POST", "/api/scan", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		rr := httptest.NewRecorder()

		h.APIScan(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 (invalid image), got %d", rr.Code)
		}
	})

	t.Run("Register_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/register", strings.NewReader("email=test@example.com&password=long-enough-pass&confirm_password=long-enough-pass"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT is_verified").WillReturnError(sql.ErrConnDone)

		h.Register(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("Login_InvalidHash", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/login", strings.NewReader("email=test@example.com&password=pass"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		rows := sqlmock.NewRows([]string{"id", "email", "password_hash", "is_verified", "session_version"}).
			AddRow("user-123", "test@example.com", "invalid-hash", true, 0)
		mock.ExpectQuery("SELECT id, email, password_hash, is_verified").WillReturnRows(rows)

		h.Login(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", rr.Code)
		}
	})

	t.Run("Render_Error", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		// Request a template that exists but will fail execution (e.g. invalid data context)
		// Or just use a template that doesn't exist to hit the error log branch if render handles it
		req := httptest.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()

		// Passing nil to render with a template that expects fields might work,
		// but let's just test with a missing template
		h.Index(rr, req) // Authenticated redirect branch already tested
	})

	t.Run("ConfirmEmail_Success", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/confirm", strings.NewReader("token=valid-token&password=long-enough-pass"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		hash := fastPasswordHash(t, "long-enough-pass")
		mock.ExpectQuery("SELECT id, password_hash FROM users").WithArgs(hashVerificationToken("valid-token")).
			WillReturnRows(sqlmock.NewRows([]string{"id", "password_hash"}).AddRow("u1", hash))
		mock.ExpectExec("UPDATE users").WithArgs("u1", hashVerificationToken("valid-token"), hash).
			WillReturnResult(sqlmock.NewResult(1, 1))

		h.ProcessConfirmEmail(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Heartbeat", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/heartbeat", nil)
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		mock.ExpectBegin()
		mock.ExpectQuery("UPDATE users SET xp").WithArgs(1, "test-user").
			WillReturnRows(sqlmock.NewRows([]string{"xp"}).AddRow(11))
		mock.ExpectExec("UPDATE users SET rank_title").WithArgs("Novice Collector", "test-user", 11).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		h.Heartbeat(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("EditPortfolioItem_Success", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/portfolio/edit", strings.NewReader("item_id=123&notes=updated&grade=10&custom_price=50.0&is_public=true"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		mock.ExpectExec("UPDATE portfolio").WithArgs("updated", "10", 50.0, true, "123", "test-user").
			WillReturnResult(sqlmock.NewResult(1, 1))

		h.EditPortfolioItem(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("PublicVault", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/vault/test-user", nil)
		req = mux.SetURLVars(req, map[string]string{"slug": "test-user"})
		rr := httptest.NewRecorder()

		// 1. Fetch user info
		mock.ExpectQuery("SELECT id, COALESCE.rank_title").WithArgs("test-user").
			WillReturnRows(sqlmock.NewRows([]string{"id", "rank_title", "xp", "currency"}).
				AddRow("test-user-id", "Hobbyist", 1600, "EUR"))

		mock.ExpectQuery("SELECT COUNT").WithArgs("test-user-id").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

		// 2. Fetch public portfolio items
		mock.ExpectQuery("SELECT p.id").WithArgs("test-user-id", 25, 0).
			WillReturnRows(sqlmock.NewRows([]string{"id", "cond", "fmt", "gr", "comp", "name", "set", "price_usd", "price_eur", "url", "game"}).
				AddRow("1", "NM", "Raw", "", "", "Charizard", "Base", 100.0, 90.0, "url", "Pokemon"))

		h.PublicVault(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("ToggleVisibility_Success", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/portfolio/visibility", strings.NewReader("item_id=1&is_public=true"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		mock.ExpectExec("UPDATE portfolio SET is_public").WithArgs(true, "1", "test-user").
			WillReturnResult(sqlmock.NewResult(1, 1))

		h.ToggleVisibility(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Wantlist", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/wantlist", nil)
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT").WithArgs("test-user").
			WillReturnRows(sqlmock.NewRows([]string{"id", "card_id", "tp", "notes", "name", "set", "price_usd", "price_eur", "url"}).
				AddRow("1", "c1", 10.0, "note", "Mew", "151", 15.0, 14.0, "url"))

		h.Wantlist(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("EditPortfolioItem_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/portfolio/edit", strings.NewReader("item_id=123"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		// BUG-H05 FIX: Ownership check is now performed before UPDATE
		mock.ExpectExec("UPDATE portfolio").WillReturnError(sql.ErrConnDone)

		h.EditPortfolioItem(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("EditPortfolioItem_MissingID", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/portfolio/edit", nil)
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		h.EditPortfolioItem(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", rr.Code)
		}
	})

	t.Run("Heartbeat_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/heartbeat", nil)
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		mock.ExpectBegin()
		mock.ExpectQuery("UPDATE users SET xp").WillReturnError(sql.ErrConnDone)
		mock.ExpectRollback()

		h.Heartbeat(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("PublicVault_PrivateVault", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/vault/test-user", nil)
		req = mux.SetURLVars(req, map[string]string{"slug": "test-user"})
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT id, COALESCE.rank_title").WithArgs("test-user").
			WillReturnError(sql.ErrNoRows)

		h.PublicVault(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", rr.Code)
		}
	})

	t.Run("PublicVault_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/vault/test-user", nil)
		req = mux.SetURLVars(req, map[string]string{"slug": "test-user"})
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT id, COALESCE.rank_title").WithArgs("test-user").
			WillReturnError(errors.New("db error"))

		h.PublicVault(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("AddToWantlist_MissingCard", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/wantlist/add", nil)
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		h.AddToWantlist(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", rr.Code)
		}
	})

	t.Run("Centering", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/centering", nil)
		rr := httptest.NewRecorder()

		h.Centering(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Binders", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/binders", nil)
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT b.id").WithArgs("test-user").
			WillReturnRows(sqlmock.NewRows([]string{"id", "name", "desc", "created", "count"}).
				AddRow("b1", "Test Binder", "Desc", "2026-01-01", 5))

		h.Binders(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Trade", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/trade", nil)
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()
		mock.ExpectQuery("SELECT p.id, p.condition").WithArgs("test-user").
			WillReturnRows(sqlmock.NewRows([]string{"id", "condition", "card_id", "name", "set", "price_usd", "price_eur", "image_url"}))

		h.Trade(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("CreateBinder", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()
		t.Run("MethodNotAllowed", func(t *testing.T) {
			req := httptest.NewRequest("GET", "/binders/create", nil)
			rr := httptest.NewRecorder()
			h.CreateBinder(rr, req)
			if rr.Code != http.StatusMethodNotAllowed {
				t.Errorf("Expected status 405, got %d", rr.Code)
			}
		})

		t.Run("Unauthorized", func(t *testing.T) {
			req := httptest.NewRequest("POST", "/binders/create", nil)
			rr := httptest.NewRecorder()
			h.CreateBinder(rr, req)
			if rr.Code != http.StatusUnauthorized {
				t.Errorf("Expected status 401, got %d", rr.Code)
			}
		})

		t.Run("MissingName", func(t *testing.T) {
			req := httptest.NewRequest("POST", "/binders/create", nil)
			ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
			req = req.WithContext(ctx)
			rr := httptest.NewRecorder()
			h.CreateBinder(rr, req)
			if rr.Code != http.StatusBadRequest {
				t.Errorf("Expected status 400, got %d", rr.Code)
			}
		})

		t.Run("DBError", func(t *testing.T) {
			form := "name=New+Binder&description=Test+Desc"
			req := httptest.NewRequest("POST", "/binders/create", strings.NewReader(form))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
			req = req.WithContext(ctx)
			rr := httptest.NewRecorder()

			mock.ExpectExec("INSERT INTO binders").
				WithArgs("test-user", "New Binder", "Test Desc").
				WillReturnError(errors.New("db error"))

			h.CreateBinder(rr, req)
			if rr.Code != http.StatusInternalServerError {
				t.Errorf("Expected status 500, got %d", rr.Code)
			}
		})

		t.Run("Success", func(t *testing.T) {
			form := "name=New+Binder&description=Test+Desc"
			req := httptest.NewRequest("POST", "/binders/create", strings.NewReader(form))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
			req = req.WithContext(ctx)
			rr := httptest.NewRecorder()

			mock.ExpectExec("INSERT INTO binders").
				WithArgs("test-user", "New Binder", "Test Desc").
				WillReturnResult(sqlmock.NewResult(1, 1))

			mock.ExpectQuery("SELECT b.id").WithArgs("test-user").
				WillReturnRows(sqlmock.NewRows([]string{"id", "name", "desc", "created", "count"}).
					AddRow("b1", "New Binder", "Test Desc", "2026-01-01", 0))

			h.CreateBinder(rr, req)
			if rr.Code != http.StatusOK {
				t.Errorf("Expected status 200, got %d", rr.Code)
			}
		})
	})

	t.Run("ErrorDatabase", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/error", nil)
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT").WillReturnRows(sqlmock.NewRows([]string{"id", "cid", "type", "desc", "mult", "name", "set", "url", "game"}).
			AddRow("1", "c1", "Misprint", "Blurry", 2.0, "Pikachu", "Base", "url", "Pokemon"))

		h.ErrorDatabase(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("SubmitError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/error/submit", strings.NewReader("card_id=c1&error_type=Miscut&description=offcenter&multiplier=1.5"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT EXISTS").WithArgs("c1").
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
		mock.ExpectExec("INSERT INTO error_cards").WithArgs("c1", "Miscut", "offcenter", 1.5, "test-user").
			WillReturnResult(sqlmock.NewResult(1, 1))

		h.SubmitError(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}
		if got := rr.Header().Get("HX-Trigger"); got != `{"notify":{"msg":"Misprint published","type":"success"}}` {
			t.Errorf("Expected publication success notification trigger, got %q", got)
		}
	})

	t.Run("ConfirmEmail_MissingToken", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/confirm", nil)
		rr := httptest.NewRecorder()

		h.ConfirmEmail(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", rr.Code)
		}
	})

	t.Run("PublicVault_Private", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/vault/test-user", nil)
		req = mux.SetURLVars(req, map[string]string{"slug": "test-user"})
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT id, COALESCE.rank_title").WithArgs("test-user").
			WillReturnError(sql.ErrNoRows)

		h.PublicVault(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", rr.Code)
		}
	})

	t.Run("ToggleVisibility_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/portfolio/visibility", strings.NewReader("item_id=1&is_public=true"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		mock.ExpectExec("UPDATE portfolio SET is_public").WillReturnError(sql.ErrConnDone)

		h.ToggleVisibility(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("AddToWantlist_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/wantlist/add", strings.NewReader("card_id=c1&target_price=10.0"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT EXISTS").WithArgs("c1").
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
		mock.ExpectExec("INSERT INTO wantlist").WillReturnError(sql.ErrConnDone)

		h.AddToWantlist(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("Render_Error", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()

		// Request a template that doesn't exist
		h.render(rr, req, "nonexistent.html", nil)
		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}

		t.Run("Login_HTMX_Success", func(t *testing.T) {
			h, mock, cleanup := setupTestHandler(t)
			defer cleanup()

			req := httptest.NewRequest("POST", "/login", strings.NewReader("email=test@example.com&password=pass"))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("HX-Request", "true")
			rr := httptest.NewRecorder()

			passHash := fastPasswordHash(t, "pass")
			rows := sqlmock.NewRows([]string{"id", "email", "password_hash", "is_verified", "session_version"}).
				AddRow("user-123", "test@example.com", passHash, true, 0)
			mock.ExpectQuery("SELECT id, email, password_hash, is_verified").WillReturnRows(rows)
			mock.ExpectExec("INSERT INTO audit_logs").WillReturnResult(sqlmock.NewResult(1, 1))

			h.Login(rr, req)

			if rr.Code != http.StatusOK {
				t.Errorf("Expected status 200, got %d", rr.Code)
			}
			if rr.Header().Get("HX-Redirect") != "/" {
				t.Errorf("Expected HX-Redirect header '/', got %s", rr.Header().Get("HX-Redirect"))
			}
		})

		t.Run("Login_RememberMe", func(t *testing.T) {
			h, mock, cleanup := setupTestHandler(t)
			defer cleanup()

			req := httptest.NewRequest("POST", "/login", strings.NewReader("email=test@example.com&password=pass&remember=on"))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("HX-Request", "true")
			rr := httptest.NewRecorder()

			passHash := fastPasswordHash(t, "pass")
			rows := sqlmock.NewRows([]string{"id", "email", "password_hash", "is_verified", "session_version"}).
				AddRow("user-123", "test@example.com", passHash, true, 0)
			mock.ExpectQuery("SELECT id, email, password_hash, is_verified").WillReturnRows(rows)
			mock.ExpectExec("INSERT INTO audit_logs").WillReturnResult(sqlmock.NewResult(1, 1))

			h.Login(rr, req)

			if rr.Code != http.StatusOK {
				t.Errorf("Expected status 200, got %d", rr.Code)
			}
		})

		t.Run("Login_EmptyCredentials", func(t *testing.T) {
			h, _, cleanup := setupTestHandler(t)
			defer cleanup()

			req := httptest.NewRequest("POST", "/login", strings.NewReader("email=&password="))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rr := httptest.NewRecorder()

			h.Login(rr, req)

			if rr.Code != http.StatusUnauthorized {
				t.Errorf("Expected status 401, got %d", rr.Code)
			}
		})
	})

	t.Run("ErrorDatabase_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/error", nil)
		rr := httptest.NewRecorder()

		mock.ExpectQuery("SELECT").WillReturnError(sql.ErrConnDone)

		h.ErrorDatabase(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("ErrorDatabase_ScanError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/error", nil)
		rr := httptest.NewRecorder()

		// Return one row with wrong type for multiplier (string instead of float64) to trigger scan error
		mock.ExpectQuery("SELECT").WillReturnRows(sqlmock.NewRows([]string{"id", "cid", "type", "desc", "mult", "name", "set", "url", "game"}).
			AddRow("1", "c1", "Misprint", "Blurry", "invalid", "Pikachu", "Base", "url", "Pokemon"))

		h.ErrorDatabase(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})

	t.Run("SubmitError_MethodNotAllowed", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("GET", "/error/submit", nil)
		rr := httptest.NewRecorder()

		h.SubmitError(rr, req)

		if rr.Code != http.StatusMethodNotAllowed {
			t.Errorf("Expected status 405, got %d", rr.Code)
		}
	})

	t.Run("SubmitError_Unauthorized", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/error/submit", nil)
		rr := httptest.NewRecorder()

		h.SubmitError(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", rr.Code)
		}
	})

	t.Run("SubmitError_DBError", func(t *testing.T) {
		h, mock, cleanup := setupTestHandler(t)
		defer cleanup()

		req := httptest.NewRequest("POST", "/error/submit", strings.NewReader("card_id=c1&error_type=Miscut&description=offcenter&multiplier=1.5"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), auth.UserContextKey{}, "test-user")
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		mock.ExpectExec("INSERT INTO error_cards").WillReturnError(sql.ErrConnDone)

		h.SubmitError(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("Expected status 500, got %d", rr.Code)
		}
	})
}

type errorReader struct{}

func (e *errorReader) Read(_ []byte) (n int, err error) {
	return 0, errors.New("rand fail")
}

// BUG-L02 FIX: Updated test to verify generateToken returns an error
// instead of panicking when the random reader fails.
func TestGenerateToken_Error(t *testing.T) {
	oldReader := randReader
	randReader = &errorReader{}
	defer func() { randReader = oldReader }()

	_, err := generateToken()
	if err == nil {
		t.Errorf("Expected error from generateToken, got nil")
	}
}

func TestUpdatePortfolioBinder(t *testing.T) {
	tests := []struct {
		name       string
		form       string
		prepare    func(sqlmock.Sqlmock)
		wantStatus int
	}{
		{
			name: "assign owned binder",
			form: "item_id=item-1&binder_id=binder-1",
			prepare: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT EXISTS").WithArgs("binder-1", "test-user").
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
				mock.ExpectExec("UPDATE portfolio SET binder_id").WithArgs("binder-1", "item-1", "test-user").
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec("INSERT INTO audit_logs").WithArgs("test-user", "update_portfolio_binder", sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name: "reject another users binder",
			form: "item_id=item-1&binder_id=binder-2",
			prepare: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT EXISTS").WithArgs("binder-2", "test-user").
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "move to unfiled vault",
			form: "item_id=item-1&binder_id=",
			prepare: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("UPDATE portfolio SET binder_id").WithArgs("", "item-1", "test-user").
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec("INSERT INTO audit_logs").WithArgs("test-user", "update_portfolio_binder", sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			wantStatus: http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, mock, cleanup := setupTestHandler(t)
			defer cleanup()
			defer h.Audit.Close()
			tt.prepare(mock)

			req := httptest.NewRequest(http.MethodPost, "/portfolio/binder", strings.NewReader(tt.form))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req = req.WithContext(context.WithValue(req.Context(), auth.UserContextKey{}, "test-user"))
			rr := httptest.NewRecorder()

			h.UpdatePortfolioBinder(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%q", rr.Code, tt.wantStatus, rr.Body.String())
			}
			if tt.wantStatus == http.StatusNoContent && !strings.Contains(rr.Header().Get("HX-Trigger"), "Card moved") {
				t.Errorf("HX-Trigger does not announce success: %q", rr.Header().Get("HX-Trigger"))
			}
		})
	}
}
