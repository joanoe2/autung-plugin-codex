package main

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type testLogger struct{}

func (l *testLogger) Debugf(string, ...interface{}) {}
func (l *testLogger) Infof(string, ...interface{})  {}
func (l *testLogger) Warnf(string, ...interface{})  {}
func (l *testLogger) Errorf(string, ...interface{}) {}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newTestMoodle(t *testing.T, handler func(*http.Request) string) *Moodle {
	t.Helper()
	m := NewMoodle("http://moodle.test", "token", &testLogger{})
	m.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			body := handler(req)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		}),
	}
	return m
}

func parseFormValues(t *testing.T, req *http.Request) url.Values {
	t.Helper()
	body, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("read body error: %v", err)
	}
	values, err := url.ParseQuery(string(body))
	if err != nil {
		t.Fatalf("parse query error: %v", err)
	}
	return values
}

func TestMoodle_GetCourse(t *testing.T) {
	m := newTestMoodle(t, func(req *http.Request) string {
		if got := req.URL.Query().Get("wsfunction"); got != "core_course_get_courses" {
			t.Fatalf("unexpected wsfunction: %s", got)
		}
		return `{"courses":[{"id":101,"fullname":"Sample","shortname":"SMP","categoryid":1,"summary":""}]}`
	})
	c, err := m.GetCourse(101)
	if err != nil {
		t.Fatalf("GetCourse error: %v", err)
	}
	if c.Id != 101 {
		t.Fatalf("expected course id 101, got %d", c.Id)
	}
}

func TestMoodle_CreateCourse(t *testing.T) {
	m := newTestMoodle(t, func(req *http.Request) string {
		if got := req.URL.Query().Get("wsfunction"); got != "core_course_create_courses" {
			t.Fatalf("unexpected wsfunction: %s", got)
		}
		return `{"courses":[{"id":202,"fullname":"Duplicado","shortname":"DUP_202","categoryid":1}]}`
	})
	src := Course{Id: 1, Fullname: "Original", Shortname: "ORIG", Categoryid: 1}
	c, err := m.CreateCourse(src, "Duplicado", "DUP_202")
	if err != nil {
		t.Fatalf("CreateCourse error: %v", err)
	}
	if c.Id != 202 {
		t.Fatalf("expected created course id 202, got %d", c.Id)
	}
}

func TestMoodle_CopyPageFromSourceToDestination(t *testing.T) {
	m := newTestMoodle(t, func(req *http.Request) string {
		switch req.URL.Query().Get("wsfunction") {
		case "mod_page_get_pages_by_courses":
			return `{"pages":[{"id":1,"name":"Intro","title":"Intro","content":"Hello","contentformat":1}]}`
		case "core_page_create_pages":
			return `{"pages":[{"id":11,"name":"Intro","title":"Intro","content":"","contentformat":1}]}`
		default:
			t.Fatalf("unexpected wsfunction: %s", req.URL.Query().Get("wsfunction"))
		}
		return ""
	})
	if err := m.CopyPageFromSourceToDestination(1, 2, "Intro"); err != nil {
		t.Fatalf("CopyPageFromSourceToDestination error: %v", err)
	}
}

func TestMoodle_CreatePagePluginReturnsCMID(t *testing.T) {
	m := newTestMoodle(t, func(req *http.Request) string {
		if got := req.URL.Query().Get("wsfunction"); got != "local_autungpage_create_page" {
			t.Fatalf("unexpected wsfunction: %s", got)
		}
		form := parseFormValues(t, req)
		if got := form.Get("courseid"); got != "53" {
			t.Fatalf("expected courseid=53, got %q", got)
		}
		if got := form.Get("name"); got != "Introducción a los Bucles" {
			t.Fatalf("expected name payload, got %q", got)
		}
		if got := form.Get("content"); got != "<h2>Bucles</h2>" {
			t.Fatalf("expected content payload, got %q", got)
		}
		if got := form.Get("section"); got != "1" {
			t.Fatalf("expected section=1, got %q", got)
		}
		return `{"status":true,"pageid":1667,"cmid":2369,"name":"Introducción a los Bucles","content":"<h2>Bucles</h2>"}`
	})
	page, err := m.CreatePagePlugin(53, "Introducción a los Bucles", "<h2>Bucles</h2>", 1)
	if err != nil {
		t.Fatalf("CreatePagePlugin error: %v", err)
	}
	if page.Id != 1667 {
		t.Fatalf("expected page id 1667, got %d", page.Id)
	}
	if page.Cmid != 2369 {
		t.Fatalf("expected cmid 2369, got %d", page.Cmid)
	}
}

func TestMoodle_UpdatePagePluginSendsPageID(t *testing.T) {
	m := newTestMoodle(t, func(req *http.Request) string {
		if got := req.URL.Query().Get("wsfunction"); got != "local_autungpage_update_page" {
			t.Fatalf("unexpected wsfunction: %s", got)
		}
		form := parseFormValues(t, req)
		if got := form.Get("pageid"); got != "1667" {
			t.Fatalf("expected pageid=1667, got %q", got)
		}
		if got := form.Get("cmid"); got != "" {
			t.Fatalf("expected cmid to be omitted, got %q", got)
		}
		if got := form.Get("name"); got != "Nuevo Título" {
			t.Fatalf("expected name payload, got %q", got)
		}
		if got := form.Get("content"); got != "<p>Actualizado</p>" {
			t.Fatalf("expected content payload, got %q", got)
		}
		return `{"status":true}`
	})
	if err := m.UpdatePagePlugin(1667, "Nuevo Título", "<p>Actualizado</p>"); err != nil {
		t.Fatalf("UpdatePagePlugin error: %v", err)
	}
}

func TestMoodle_UpdatePagePluginByCMIDResolvesCourseFirst(t *testing.T) {
	var calls []string
	m := newTestMoodle(t, func(req *http.Request) string {
		fn := req.URL.Query().Get("wsfunction")
		calls = append(calls, fn)
		switch fn {
		case "core_course_get_course_module":
			form := parseFormValues(t, req)
			if got := form.Get("cmid"); got != "2369" {
				t.Fatalf("expected cmid=2369, got %q", got)
			}
			return `{"cm":{"id":2369,"course":53}}`
		case "local_autungpage_update_page":
			form := parseFormValues(t, req)
			if got := form.Get("cmid"); got != "2369" {
				t.Fatalf("expected cmid=2369, got %q", got)
			}
			if got := form.Get("courseid"); got != "" {
				t.Fatalf("expected courseid to be omitted from the update call, got %q", got)
			}
			if got := form.Get("pageid"); got != "" {
				t.Fatalf("expected pageid to be omitted, got %q", got)
			}
			if got := form.Get("name"); got != "Otro Título" {
				t.Fatalf("expected name payload, got %q", got)
			}
			if got := form.Get("content"); got != "<p>Nuevo contenido</p>" {
				t.Fatalf("expected content payload, got %q", got)
			}
			return `{"status":true}`
		default:
			t.Fatalf("unexpected wsfunction: %s", fn)
		}
		return ""
	})
	courseID, err := m.UpdatePagePluginByCMID(2369, "Otro Título", "<p>Nuevo contenido</p>")
	if err != nil {
		t.Fatalf("UpdatePagePluginByCMID error: %v", err)
	}
	if courseID != 53 {
		t.Fatalf("expected resolved course id 53, got %d", courseID)
	}
	if len(calls) != 2 || calls[0] != "core_course_get_course_module" || calls[1] != "local_autungpage_update_page" {
		t.Fatalf("expected course lookup before update, got call order: %v", calls)
	}
}

func TestMoodle_UpdatePagePluginByCMIDFailsWhenCourseUnresolved(t *testing.T) {
	m := newTestMoodle(t, func(req *http.Request) string {
		if got := req.URL.Query().Get("wsfunction"); got != "core_course_get_course_module" {
			t.Fatalf("unexpected wsfunction: %s", got)
		}
		return `{"exception":"invalid_parameter_exception","errorcode":"invalidparameter"}`
	})
	if _, err := m.UpdatePagePluginByCMID(2369, "Otro Título", "<p>Nuevo contenido</p>"); err == nil {
		t.Fatal("expected error when course module cannot be resolved, got nil")
	}
}

func TestMoodle_UpdatePagePluginRejectsInvalidIdentifiers(t *testing.T) {
	m := newTestMoodle(t, func(req *http.Request) string {
		t.Fatalf("unexpected HTTP request: %s", req.URL.String())
		return ""
	})

	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "pageid zero",
			run: func() error {
				return m.UpdatePagePlugin(0, "Ignored", "Ignored")
			},
		},
		{
			name: "cmid zero",
			run: func() error {
				_, err := m.UpdatePagePluginByCMID(0, "Ignored", "Ignored")
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(); err == nil {
				t.Fatal("expected validation error, got nil")
			}
		})
	}
}
